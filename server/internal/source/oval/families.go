package oval

import (
	ovalconfig "github.com/vulsio/goval-dictionary/config"

	"github.com/d-bryan/vulnfeed/server/internal/config"
)

// family is one OVAL family: our name, which configuration keys, --family,
// /v1/sources and the API path use (owner decision O2 a), and how goval names
// and loads it (design D3).
type family struct {
	// name is our family name, such as "suse-enterprise-server".
	name string
	// key is the release list's key under sources.oval, such as
	// "suse.suse-enterprise-server".
	key string
	// goval is goval-dictionary's family string, such as
	// "suse.linux.enterprise.server", which its tables store.
	goval string
	// servicePacks is true when a configured release with no dot also
	// serves its service-pack releases, <release>.<n> (design D8, O1 a).
	servicePacks bool
	// releases reads the family's configured releases.
	releases func(config.OVALSource) []string
	// fetch is the family's default fetch step, upstream's fetcher or the
	// ported one (fetch.go); WithFetchSteps replaces it in tests.
	fetch FetchStep
	// build turns one release's fetched files into roots (glue_<distro>.go).
	build buildStep
}

// families lists every OVAL family in the fixed order of the oval-source
// spec, "OVAL release items".
var families = []family{
	{
		name: "debian", key: "debian", goval: ovalconfig.Debian,
		releases: func(c config.OVALSource) []string { return c.Debian },
		fetch:    fetchDebian, build: buildDebian,
	},
	{
		name: "ubuntu", key: "ubuntu", goval: ovalconfig.Ubuntu,
		releases: func(c config.OVALSource) []string { return c.Ubuntu },
		fetch:    fetchUbuntu, build: buildUbuntu,
	},
	{
		name: "alpine", key: "alpine", goval: ovalconfig.Alpine,
		releases: func(c config.OVALSource) []string { return c.Alpine },
		fetch:    fetchAlpine, build: buildAlpine,
	},
	{
		name: "redhat", key: "redhat", goval: ovalconfig.RedHat,
		releases: func(c config.OVALSource) []string { return c.RedHat },
		fetch:    fetchRedHat, build: buildRedHat,
	},
	{
		name: "oracle", key: "oracle", goval: ovalconfig.Oracle,
		releases: func(c config.OVALSource) []string { return c.Oracle },
		fetch:    fetchOracle, build: buildOracle,
	},
	{
		name: "amazon", key: "amazon", goval: ovalconfig.Amazon,
		releases: func(c config.OVALSource) []string { return c.Amazon },
		fetch:    fetchAmazon, build: buildAmazon,
	},
	{
		name: "fedora", key: "fedora", goval: ovalconfig.Fedora,
		releases: func(c config.OVALSource) []string { return c.Fedora },
		fetch:    fetchFedoraRelease, build: buildFedora,
	},
	{
		name: "suse-enterprise-server", key: "suse.suse-enterprise-server", goval: ovalconfig.SUSEEnterpriseServer, servicePacks: true,
		releases: func(c config.OVALSource) []string { return c.SUSE.SUSEEnterpriseServer },
		fetch:    fetchSUSE(ovalconfig.SUSEEnterpriseServer), build: buildSUSE(ovalconfig.SUSEEnterpriseServer),
	},
	{
		name: "opensuse-leap", key: "suse.opensuse-leap", goval: ovalconfig.OpenSUSELeap, servicePacks: true,
		releases: func(c config.OVALSource) []string { return c.SUSE.OpenSUSELeap },
		fetch:    fetchSUSE(ovalconfig.OpenSUSELeap), build: buildSUSE(ovalconfig.OpenSUSELeap),
	},
}

// familyByName returns the family with our name, or nil.
func familyByName(name string) *family {
	for i := range families {
		if families[i].name == name {
			return &families[i]
		}
	}
	return nil
}

// switchKey is the configuration key of a family's release list.
func (f *family) switchKey() string { return "sources.oval." + f.key }
