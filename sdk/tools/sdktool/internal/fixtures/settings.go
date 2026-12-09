package fixtures

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Item is one item of a vulnfeed storage.dir: a CVE or CPE feed, an OVAL
// release, or MSRC (ADR-0022).
type Item struct {
	Source string
	Name   string
}

// Path is the item's directory under storage.dir, for example "cve/nvd",
// "oval/debian-12" or "msrc/msrc".
func (i Item) Path() string { return i.Source + "/" + i.Name }

// Config is what the snapshot needs from the settings file: the items it
// enables and the commit MSRC data is pinned to (empty when not pinned).
type Config struct {
	Items   []Item
	MSRCRef string
}

// ReadSettings reads the enabled items of a vulnfeed settings file, in source
// order cve, cpe, oval, msrc and then the file's own order.
func ReadSettings(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var doc struct {
		Sources struct {
			CVE  yaml.Node `yaml:"cve"`
			CPE  yaml.Node `yaml:"cpe"`
			OVAL yaml.Node `yaml:"oval"`
			MSRC struct {
				Enabled bool   `yaml:"enabled"`
				Ref     string `yaml:"ref"`
			} `yaml:"msrc"`
		} `yaml:"sources"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	var c Config
	for _, feeds := range []struct {
		source string
		node   *yaml.Node
	}{{"cve", &doc.Sources.CVE}, {"cpe", &doc.Sources.CPE}} {
		if err := eachPair(feeds.node, func(feed string, v *yaml.Node) error {
			var on bool
			if err := v.Decode(&on); err != nil {
				return fmt.Errorf("%s: sources.%s.%s: %w", path, feeds.source, feed, err)
			}
			if on {
				c.Items = append(c.Items, Item{feeds.source, feed})
			}
			return nil
		}); err != nil {
			return Config{}, err
		}
	}
	err = eachPair(&doc.Sources.OVAL, func(family string, v *yaml.Node) error {
		switch v.Kind {
		case yaml.SequenceNode:
			return c.addReleases(path, family, v)
		case yaml.MappingNode:
			// SUSE lists its releases per sub-family; each sub-family names the item.
			return eachPair(v, func(sub string, rel *yaml.Node) error { return c.addReleases(path, sub, rel) })
		default:
			return fmt.Errorf("%s: sources.oval.%s is neither a release list nor sub-families", path, family)
		}
	})
	if err != nil {
		return Config{}, err
	}
	if doc.Sources.MSRC.Enabled {
		c.Items = append(c.Items, Item{"msrc", "msrc"})
		c.MSRCRef = doc.Sources.MSRC.Ref
	}
	return c, nil
}

func (c *Config) addReleases(path, family string, v *yaml.Node) error {
	var releases []string
	if err := v.Decode(&releases); err != nil {
		return fmt.Errorf("%s: sources.oval %s: %w", path, family, err)
	}
	for _, r := range releases {
		c.Items = append(c.Items, Item{"oval", family + "-" + r})
	}
	return nil
}

// eachPair calls fn for each key of a mapping node in file order; an absent
// node has no pairs.
func eachPair(n *yaml.Node, fn func(key string, v *yaml.Node) error) error {
	if n.Kind == 0 {
		return nil
	}
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: want a mapping", n.Line)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if err := fn(n.Content[i].Value, n.Content[i+1]); err != nil {
			return err
		}
	}
	return nil
}
