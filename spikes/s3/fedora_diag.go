package s3

// DIAGNOSTIC, not the method as written. If the as-written Fedora glue fails,
// this answers the follow-up: does Fedora 44/45 data load when the fetch
// skips the Modular repository? It is a port of the non-modular half of
// github.com/vulsio/goval-dictionary v0.15.3 fetcher/fedora (fedora.go and
// types.go: FetchUpdateInfosFedora minus fetchModulesFedora, with the
// unexported helpers it needs), Copyright the goval-dictionary authors,
// Apache License 2.0. Changes: the Modular request and merge are dropped;
// everything else is line for line.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/inconshreveable/log15"
	"golang.org/x/xerrors"

	"github.com/vulsio/goval-dictionary/db"
	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"
	models "github.com/vulsio/goval-dictionary/models/fedora"
	"github.com/vulsio/goval-dictionary/util"
)

const (
	diagArchX8664    = "x86_64"
	diagArchAarch64  = "aarch64"
	diagPubUpdateURL = "https://dl.fedoraproject.org/pub/fedora/linux/updates/%s/Everything/%s/repodata/repomd.xml"
	diagArchiveURL   = "https://archives.fedoraproject.org/pub/archive/fedora/linux/updates/%s/Everything/%s/repodata/repomd.xml"
	diagBugZillaURL  = "https://bugzilla.redhat.com/show_bug.cgi?ctype=xml&id=%s"
)

type diagRepoMd struct {
	RepoList []diagRepo `xml:"data"`
}

type diagRepo struct {
	Type     string `xml:"type,attr"`
	Location struct {
		Href string `xml:"href,attr"`
	} `xml:"location"`
}

type diagBugzillaXML struct {
	Blocked []string `xml:"bug>blocked"`
	Alias   string   `xml:"bug>alias"`
}

// fetchFedoraEverythingOnly is fetchFedora with the diagnostic fetcher.
func fetchFedoraEverythingOnly(driver db.DB, args []string) (rep Report, err error) {
	if _, err := prepareFetchMeta(driver); err != nil {
		return rep, err
	}
	uinfos, err := diagFetchUpdateInfosFedora(util.Unique(args))
	if err != nil {
		return rep, xerrors.Errorf("Failed to fetch files. err: %w", err)
	}
	return insertFedora(driver, uinfos)
}

func diagFetchUpdateInfosFedora(versions []string) (map[string]*models.Updates, error) {
	uinfos := make(map[string]map[string]models.UpdateInfo, len(versions))
	for _, arch := range []string{diagArchX8664, diagArchAarch64} {
		reqs := diagNewFedoraFetchRequests(versions, arch)
		everythingResults, err := diagFetchEverythingFedora(reqs)
		if err != nil {
			return nil, xerrors.Errorf("fetchEverythingFedora. err: %w", err)
		}
		for osVer, result := range everythingResults {
			if _, ok := uinfos[osVer]; !ok {
				uinfos[osVer] = make(map[string]models.UpdateInfo, len(result.UpdateList))
			}
			for _, uinfo := range result.UpdateList {
				if tmp, ok := uinfos[osVer][uinfo.ID]; ok {
					uinfo.Packages = diagUniquePackages(append(uinfo.Packages, tmp.Packages...))
				}
				uinfos[osVer][uinfo.ID] = uinfo
			}
		}
	}
	results := map[string]*models.Updates{}
	for osver, uinfoIDs := range uinfos {
		u := &models.Updates{}
		for _, uinfo := range uinfoIDs {
			u.UpdateList = append(u.UpdateList, uinfo)
		}
		results[osver] = u
	}
	for version, v := range results {
		log15.Info(fmt.Sprintf("%d Advisories for Fedora %s Fetched", len(v.UpdateList), version))
	}
	return results, nil
}

func diagNewFedoraFetchRequests(target []string, arch string) (reqs []fetchutil.FetchRequest) {
	for _, v := range target {
		n, err := strconv.Atoi(v)
		if err != nil {
			continue
		}
		u := diagPubUpdateURL
		switch {
		case n < 32:
			continue
		case n < 42:
			u = diagArchiveURL
		}
		reqs = append(reqs, fetchutil.FetchRequest{Target: v, URL: fmt.Sprintf(u, v, arch), MIMEType: fetchutil.MIMETypeXML})
	}
	return reqs
}

func diagFetchEverythingFedora(reqs []fetchutil.FetchRequest) (map[string]*models.Updates, error) {
	if len(reqs) == 0 {
		return nil, xerrors.New("There are no versions to fetch")
	}
	feeds, err := fetchutil.FetchFeedFiles(reqs)
	if err != nil {
		return nil, xerrors.Errorf("Failed to fetch feed file, err: %w", err)
	}
	updateInfoReqs, err := diagExtractInfoFromRepoMd(feeds, "updateinfo")
	if err != nil {
		return nil, xerrors.Errorf("Failed to extract updateinfo from xml, err: %w", err)
	}
	if len(updateInfoReqs) == 0 {
		return nil, xerrors.New("No updateinfo field in the repomd")
	}
	updates, err := fetchutil.FetchFeedFiles(updateInfoReqs)
	if err != nil {
		return nil, xerrors.Errorf("Failed to fetch. err: %w", err)
	}
	return diagParseFetchResultsFedora(updates)
}

var diagVariousFlawsPattern = regexp.MustCompile(`.*\.\.\..*various flaws.*`)

func diagParseFetchResultsFedora(results []fetchutil.FetchResult) (map[string]*models.Updates, error) {
	updateInfos := make(map[string]*models.Updates, len(results))
	for _, r := range results {
		var updateInfo models.Updates
		if err := xml.NewDecoder(bytes.NewReader(r.Body)).Decode(&updateInfo); err != nil {
			return nil, xerrors.Errorf("Failed to decode XML, err: %w", err)
		}
		var securityUpdate []models.UpdateInfo
		for _, update := range updateInfo.UpdateList {
			if update.Type != "security" {
				continue
			}
			cveIDs := []string{}
			for _, ref := range update.References {
				var ids []string
				if diagIsTitleReliable(ref.Title) {
					ids = fetchutil.CveIDPattern.FindAllString(ref.Title, -1)
					if ids == nil {
						ids = fetchutil.CveIDPattern.FindAllString(update.Description, -1)
					}
				} else {
					var err error
					ids, err = diagFetchCveIDsFromBugzilla(ref.ID)
					if err != nil {
						return nil, xerrors.Errorf("Failed to fetch CVE-IDs from bugzilla, err: %w", err)
					}
				}
				if ids != nil {
					cveIDs = append(cveIDs, ids...)
				}
			}
			update.CVEIDs = fetchutil.UniqueStrings(cveIDs)
			securityUpdate = append(securityUpdate, update)
		}
		updateInfo.UpdateList = securityUpdate
		updateInfos[r.Target] = &updateInfo
	}
	return updateInfos, nil
}

func diagIsTitleReliable(title string) bool {
	if diagVariousFlawsPattern.MatchString(title) {
		return false
	}
	return len(fetchutil.CveIDPattern.FindAllString(title, -1)) == strings.Count(title, "CVE-")
}

func diagFetchCveIDsFromBugzilla(id string) ([]string, error) {
	req := fetchutil.FetchRequest{URL: fmt.Sprintf(diagBugZillaURL, id), LogSuppressed: true, MIMEType: fetchutil.MIMETypeXML}
	log15.Info("Fetch CVE-ID list from bugzilla.redhat.com", "URL", req.URL)
	body, err := fetchutil.FetchFeedFiles([]fetchutil.FetchRequest{req})
	if err != nil {
		return nil, xerrors.Errorf("Failed to fetch CVE-ID list, err: %w", err)
	}
	var b diagBugzillaXML
	if err = xml.Unmarshal(body[0].Body, &b); err != nil {
		return nil, xerrors.Errorf("Failed to unmarshal xml. url: %s, err: %w", req.URL, err)
	}
	reqs := make([]fetchutil.FetchRequest, len(b.Blocked))
	for i, v := range b.Blocked {
		reqs[i] = fetchutil.FetchRequest{URL: fmt.Sprintf(diagBugZillaURL, v), LogSuppressed: true, MIMEType: fetchutil.MIMETypeXML}
	}
	results, err := fetchutil.FetchFeedFiles(reqs)
	if err != nil {
		return nil, xerrors.Errorf("Failed to fetch CVE-IDs, err: %w", err)
	}
	var ids []string
	for _, result := range results {
		var b diagBugzillaXML
		if err = xml.Unmarshal(result.Body, &b); err != nil {
			return nil, xerrors.Errorf("Failed to unmarshal xml. url: %s, err: %w", req.URL, err)
		}
		if b.Alias != "" {
			ids = append(ids, b.Alias)
		}
	}
	log15.Info(fmt.Sprintf("%d CVE-IDs fetched", len(ids)))
	return ids, nil
}

func diagExtractInfoFromRepoMd(results []fetchutil.FetchResult, rt string) ([]fetchutil.FetchRequest, error) {
	var out []fetchutil.FetchRequest
	for _, r := range results {
		var repoMd diagRepoMd
		if err := xml.NewDecoder(bytes.NewBuffer(r.Body)).Decode(&repoMd); err != nil {
			return nil, xerrors.Errorf("Failed to decode repomd of version %s. err: %w", r.Target, err)
		}
		for _, repo := range repoMd.RepoList {
			if repo.Type != rt {
				continue
			}
			u, err := url.Parse(r.URL)
			if err != nil {
				return nil, xerrors.Errorf("Failed to parse URL in XML. err: %w", err)
			}
			u.Path = strings.Replace(u.Path, "repodata/repomd.xml", repo.Location.Href, 1)
			var mt fetchutil.MIMEType
			switch ext := filepath.Ext(path.Base(repo.Location.Href)); ext {
			case ".gz":
				mt = fetchutil.MIMETypeGzip
			case ".xz":
				mt = fetchutil.MIMETypeXz
			case ".zst":
				mt = fetchutil.MIMETypeZst
			default:
				return nil, xerrors.Errorf("%q is not supported extension", ext)
			}
			out = append(out, fetchutil.FetchRequest{URL: u.String(), Target: r.Target, MIMEType: mt})
			break
		}
	}
	return out, nil
}

func diagUniquePackages(pkgs []models.Package) []models.Package {
	tmp := make(map[string]models.Package)
	ret := make([]models.Package, 0, len(pkgs))
	for _, pkg := range pkgs {
		tmp[pkg.Filename] = pkg
	}
	for _, v := range tmp {
		ret = append(ret, v)
	}
	return ret
}
