package oval

// This file ports the non-modular half of goval-dictionary v0.15.3 (tag
// commit 2f5e347e8c3a) fetcher/fedora, fedora.go and types.go, Copyright the
// goval-dictionary authors, Apache License 2.0
// (licence shipped with the binary). Owner decision of 2026-11-26 (ADR-001
// note); design D4.
//
// goval's FetchUpdateInfosFedora also fetches each release's Modular
// repository and fails when it is missing; Fedora retired Modular, so it
// fails for every current release (TEST-003). Changes from upstream, and only
// these:
//   - FetchUpdateInfosFedora becomes fetchFedora, without the Modular request
//     (newFedoraFetchRequests no longer builds moduleReqs; fetchModulesFedora,
//     fetchModuleFeedFilesFedora, fetchModulesYamlFedora,
//     parseModulesYamlFedora, fetchModuleInfoFromKojiPkgs, newKojiPkgsRequest,
//     mergeUpdates and the module types are not ported);
//   - the base URLs are package variables, so tests serve them from httptest;
//   - errors use fmt.Errorf with upstream's wording.
//
// TestFedoraPortMatchesUpstream fails when a goval bump changes any upstream
// declaration copied here (design D4).

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/inconshreveable/log15"
	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"
	fedoramodels "github.com/vulsio/goval-dictionary/models/fedora"
)

const (
	fedoraArchX8664   = "x86_64"
	fedoraArchAarch64 = "aarch64"
)

// The Fedora endpoints, upstream's constants. Tests replace them.
var (
	fedoraPubUpdateURL     = "https://dl.fedoraproject.org/pub/fedora/linux/updates/%s/Everything/%s/repodata/repomd.xml"
	fedoraArchiveUpdateURL = "https://archives.fedoraproject.org/pub/archive/fedora/linux/updates/%s/Everything/%s/repodata/repomd.xml"
	fedoraBugZillaURL      = "https://bugzilla.redhat.com/show_bug.cgi?ctype=xml&id=%s"
)

// fedoraRepoMd has repomd data (upstream repoMd).
type fedoraRepoMd struct {
	RepoList []fedoraRepo `xml:"data"`
}

// fedoraRepo has a repo data (upstream repo).
type fedoraRepo struct {
	Type     string         `xml:"type,attr"`
	Location fedoraLocation `xml:"location"`
}

// fedoraLocation has a location of repomd (upstream location).
type fedoraLocation struct {
	Href string `xml:"href,attr"`
}

// fedoraBugzillaXML is upstream's bugzillaXML.
type fedoraBugzillaXML struct {
	Blocked []string `xml:"bug>blocked" json:"blocked,omitempty"`
	Alias   string   `xml:"bug>alias" json:"alias,omitempty"`
}

// fetchFedora is upstream's FetchUpdateInfosFedora without the Modular
// repository: for each release, the security updates of its Everything
// repository for x86_64 and aarch64, merged by update ID with their packages
// deduplicated.
func fetchFedora(versions []string) (map[string]*fedoramodels.Updates, error) {
	// map[osVer][updateInfoID]models.UpdateInfo
	uinfos := make(map[string]map[string]fedoramodels.UpdateInfo, len(versions))
	for _, arch := range []string{fedoraArchX8664, fedoraArchAarch64} {
		reqs := newFedoraFetchRequests(versions, arch)
		everythingResults, err := fetchEverythingFedora(reqs)
		if err != nil {
			return nil, fmt.Errorf("fetchEverythingFedora. err: %w", err)
		}

		for osVer, result := range everythingResults {
			if _, ok := uinfos[osVer]; !ok {
				uinfos[osVer] = make(map[string]fedoramodels.UpdateInfo, len(result.UpdateList))
			}
			for _, uinfo := range result.UpdateList {
				if tmp, ok := uinfos[osVer][uinfo.ID]; ok {
					uinfo.Packages = uniqueFedoraPackages(append(uinfo.Packages, tmp.Packages...))
				}
				uinfos[osVer][uinfo.ID] = uinfo
			}
		}
	}

	results := map[string]*fedoramodels.Updates{}
	for osver, uinfoIDs := range uinfos {
		uinfos := &fedoramodels.Updates{}
		for _, uinfo := range uinfoIDs {
			uinfos.UpdateList = append(uinfos.UpdateList, uinfo)
		}
		results[osver] = uinfos
	}

	for version, v := range results {
		log15.Info(fmt.Sprintf("%d Advisories for Fedora %s Fetched", len(v.UpdateList), version))
	}

	return results, nil
}

// newFedoraFetchRequests is upstream's, without the Modular requests:
// releases below 32 are skipped, below 42 read the archive.
func newFedoraFetchRequests(target []string, arch string) (reqs []fetchutil.FetchRequest) {
	for _, v := range target {
		var updateURL string
		n, err := strconv.Atoi(v)
		if err != nil {
			log15.Warn("Skip unknown fedora.", "version", v)
			continue
		}

		switch {
		case n < 32:
			log15.Warn("Skip fedora because no vulnerability information provided.", "version", v)
			continue
		case n < 42:
			updateURL = fedoraArchiveUpdateURL
		default:
			updateURL = fedoraPubUpdateURL
		}

		reqs = append(reqs, fetchutil.FetchRequest{
			Target:   v,
			URL:      fmt.Sprintf(updateURL, v, arch),
			MIMEType: fetchutil.MIMETypeXML,
		})
	}
	return
}

func fetchEverythingFedora(reqs []fetchutil.FetchRequest) (map[string]*fedoramodels.Updates, error) {
	log15.Info("start fetch data from repomd.xml of non-modular package")
	feeds, err := fetchFeedFilesFedora(reqs)
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch feed file, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}

	updates, err := fetchUpdateInfosFedora(feeds)
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch updateinfo, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}

	results, err := parseFetchResultsFedora(updates)
	if err != nil {
		return nil, fmt.Errorf("Failed to parse fetch results, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}

	return results, nil
}

func fetchFeedFilesFedora(reqs []fetchutil.FetchRequest) ([]fetchutil.FetchResult, error) {
	if len(reqs) == 0 {
		return nil, errors.New("There are no versions to fetch") //nolint:staticcheck // ST1005: upstream's wording
	}
	results, err := fetchutil.FetchFeedFiles(reqs)
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}
	return results, nil
}

var errNoFedoraUpdateInfoField = errors.New("No updateinfo field in the repomd") //nolint:staticcheck // ST1005: upstream's wording

func fetchUpdateInfosFedora(results []fetchutil.FetchResult) ([]fetchutil.FetchResult, error) {
	log15.Info("start fetch updateinfo in repomd.xml")
	updateInfoReqs, err := extractInfoFromRepoMd(results, "updateinfo")
	if err != nil {
		return nil, fmt.Errorf("Failed to extract updateinfo from xml, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}

	if len(updateInfoReqs) == 0 {
		return nil, errNoFedoraUpdateInfoField
	}

	results, err = fetchutil.FetchFeedFiles(updateInfoReqs)
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}
	return results, nil
}

// variousFlawsPattern is regexp to detect title that omit the part of CVE-IDs by finding both `...` and `various flaws`
var variousFlawsPattern = regexp.MustCompile(`.*\.\.\..*various flaws.*`)

func parseFetchResultsFedora(results []fetchutil.FetchResult) (map[string]*fedoramodels.Updates, error) {
	updateInfos := make(map[string]*fedoramodels.Updates, len(results))
	for _, r := range results {
		var updateInfo fedoramodels.Updates
		if err := xml.NewDecoder(bytes.NewReader(r.Body)).Decode(&updateInfo); err != nil {
			return nil, fmt.Errorf("Failed to decode XML, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
		}
		var securityUpdate []fedoramodels.UpdateInfo
		for _, update := range updateInfo.UpdateList {
			if update.Type != "security" {
				continue
			}
			cveIDs := []string{}
			for _, ref := range update.References {
				var ids []string
				if isFedoraUpdateInfoTitleReliable(ref.Title) {
					ids = fetchutil.CveIDPattern.FindAllString(ref.Title, -1)
					if ids == nil {
						// try to correct CVE-ID from description, if title has no CVE-ID
						// NOTE: If this implementation causes the result of collecting a lot of incorrect information, fix to remove it
						ids = fetchutil.CveIDPattern.FindAllString(update.Description, -1)
					}
				} else {
					var err error
					ids, err = fetchCveIDsFromBugzilla(ref.ID)
					if err != nil {
						return nil, fmt.Errorf("Failed to fetch CVE-IDs from bugzilla, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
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

func isFedoraUpdateInfoTitleReliable(title string) bool {
	if variousFlawsPattern.MatchString(title) {
		return false
	}
	// detect unreliable CVE-ID like CVE-01-0001, CVE-aaa-bbb
	return len(fetchutil.CveIDPattern.FindAllString(title, -1)) == strings.Count(title, "CVE-")
}

func fetchCveIDsFromBugzilla(id string) ([]string, error) {
	req := fetchutil.FetchRequest{
		URL:           fmt.Sprintf(fedoraBugZillaURL, id),
		LogSuppressed: true,
		MIMEType:      fetchutil.MIMETypeXML,
	}
	log15.Info("Fetch CVE-ID list from bugzilla.redhat.com", "URL", req.URL)
	body, err := fetchutil.FetchFeedFiles([]fetchutil.FetchRequest{req})
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch CVE-ID list, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}

	var b fedoraBugzillaXML
	if err = xml.Unmarshal(body[0].Body, &b); err != nil {
		return nil, fmt.Errorf("Failed to unmarshal xml. url: %s, err: %w", req.URL, err) //nolint:staticcheck // ST1005: upstream's wording
	}

	reqs := make([]fetchutil.FetchRequest, len(b.Blocked))
	for i, v := range b.Blocked {
		reqs[i] = fetchutil.FetchRequest{
			URL:           fmt.Sprintf(fedoraBugZillaURL, v),
			LogSuppressed: true,
			MIMEType:      fetchutil.MIMETypeXML,
		}
	}

	results, err := fetchutil.FetchFeedFiles(reqs)
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch CVE-IDs, err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}

	var ids []string
	for _, result := range results {
		var b fedoraBugzillaXML
		if err = xml.Unmarshal(result.Body, &b); err != nil {
			return nil, fmt.Errorf("Failed to unmarshal xml. url: %s, err: %w", req.URL, err) //nolint:staticcheck // ST1005: upstream's wording
		}

		if b.Alias != "" {
			ids = append(ids, b.Alias)
		}
	}

	log15.Info(fmt.Sprintf("%d CVE-IDs fetched", len(ids)))
	return ids, nil
}

func extractInfoFromRepoMd(results []fetchutil.FetchResult, rt string) ([]fetchutil.FetchRequest, error) {
	var updateInfoReqs []fetchutil.FetchRequest
	for _, r := range results {
		var repoMd fedoraRepoMd
		if err := xml.NewDecoder(bytes.NewBuffer(r.Body)).Decode(&repoMd); err != nil {
			return nil, fmt.Errorf("Failed to decode repomd of version %s. err: %w", r.Target, err) //nolint:staticcheck // ST1005: upstream's wording
		}

		for _, repo := range repoMd.RepoList {
			if repo.Type != rt {
				continue
			}
			u, err := url.Parse(r.URL)
			if err != nil {
				return nil, fmt.Errorf("Failed to parse URL in XML. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
			}
			u.Path = strings.Replace(u.Path, "repodata/repomd.xml", repo.Location.Href, 1)

			mt, err := func() (fetchutil.MIMEType, error) {
				switch ext := filepath.Ext(path.Base(repo.Location.Href)); ext {
				case ".gz":
					return fetchutil.MIMETypeGzip, nil
				case ".xz":
					return fetchutil.MIMETypeXz, nil
				case ".zst":
					return fetchutil.MIMETypeZst, nil
				default:
					return fetchutil.MIMETypeUnknown, fmt.Errorf("%q is not supported extension", ext)
				}
			}()
			if err != nil {
				return nil, fmt.Errorf("Failed to get MIME Type. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
			}

			req := fetchutil.FetchRequest{
				URL:      u.String(),
				Target:   r.Target,
				MIMEType: mt,
			}
			updateInfoReqs = append(updateInfoReqs, req)
			break
		}
	}
	return updateInfoReqs, nil
}

// uniqueFedoraPackages returns deduplicated []Package by Filename
// If Filename is the same, all other information is considered to be the same
// (upstream uniquePackages).
func uniqueFedoraPackages(pkgs []fedoramodels.Package) []fedoramodels.Package {
	tmp := make(map[string]fedoramodels.Package)
	ret := make([]fedoramodels.Package, 0, len(pkgs))
	for _, pkg := range pkgs {
		tmp[pkg.Filename] = pkg
	}
	for _, v := range tmp {
		ret = append(ret, v)
	}
	return ret
}
