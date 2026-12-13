package oval

import (
	alpinefetcher "github.com/vulsio/goval-dictionary/fetcher/alpine"
	amazonfetcher "github.com/vulsio/goval-dictionary/fetcher/amazon"
	debianfetcher "github.com/vulsio/goval-dictionary/fetcher/debian"
	oraclefetcher "github.com/vulsio/goval-dictionary/fetcher/oracle"
	redhatfetcher "github.com/vulsio/goval-dictionary/fetcher/redhat"
	susefetcher "github.com/vulsio/goval-dictionary/fetcher/suse"
	ubuntufetcher "github.com/vulsio/goval-dictionary/fetcher/ubuntu"
)

// The fetch steps: the fetcher call of each upstream command
// (commands/fetch-<distro>.go at v0.15.3) for one release, as design D3's
// table names it. Each reads the whole release into memory and writes
// nothing. Upstream's HTTP client has no timeout of its own; with
// http-proxy empty it uses http.DefaultTransport, which ingest sets up with
// the fetch limits and ingest.http_proxy (harden-ingest-fetch design D1, D2).

func fetchDebian(rel string) (Fetched, error) {
	rs, err := debianfetcher.FetchFiles([]string{rel})
	return Fetched{Files: rs}, err
}

func fetchUbuntu(rel string) (Fetched, error) {
	rs, err := ubuntufetcher.FetchFiles([]string{rel})
	return Fetched{Files: rs}, err
}

func fetchAlpine(rel string) (Fetched, error) {
	rs, err := alpinefetcher.FetchFiles([]string{rel})
	return Fetched{Files: rs}, err
}

func fetchRedHat(rel string) (Fetched, error) {
	m, err := redhatfetcher.FetchFiles([]string{rel})
	return Fetched{Files: m[rel]}, err
}

// fetchOracle reads elsa-all, every Oracle Linux release in one file; the
// build keeps rel's definitions.
func fetchOracle(string) (Fetched, error) {
	rs, err := oraclefetcher.FetchFiles()
	return Fetched{Files: rs}, err
}

// fetchAmazon returns no updateinfo for a release upstream does not know
// ("Skip unknown amazon"); Load then fails the item (design D6).
func fetchAmazon(rel string) (Fetched, error) {
	m, err := amazonfetcher.FetchFiles([]string{rel})
	return Fetched{Amazon: m[rel]}, err
}

// fetchFedoraRelease is the ported fetcher (fedora.go; ADR-001 note of
// 2026-11-26).
func fetchFedoraRelease(rel string) (Fetched, error) {
	m, err := fetchFedora([]string{rel})
	return Fetched{Fedora: m[rel]}, err
}

// fetchSUSE returns the fetch step of one SUSE family, by goval's family
// string, which is also the feed file's name prefix.
func fetchSUSE(suseType string) FetchStep {
	return func(rel string) (Fetched, error) {
		rs, err := susefetcher.FetchFiles(suseType, []string{rel})
		return Fetched{Files: rs}, err
	}
}
