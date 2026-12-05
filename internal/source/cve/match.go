package cve

// This file copies the CPE matching of go-cve-dictionary v0.16.2 (tag commit
// 17c1697f8067) db/db.go, Copyright 2016 kotakanbe, Apache License 2.0
// (licence shipped with the binary): match, isSamePartVendorProduct and
// filterCveDetailByCpeURI, and their helpers makeVersionConstraint,
// matchSemver, matchRpmVer, matchPANOSVer, isSuperORSubset and
// isCpeURIAlsoDefinedInVerifiedDataSource. Changed from upstream: match is
// cpeMatch, isSamePartVendorProduct is samePartVendorProduct and
// filterCveDetailByCpeURI is filterByCpeURI; the log.Debugf calls are
// dropped, so an error filterCveDetailByCpeURI only logged is discarded;
// xerrors.Errorf is fmt.Errorf with %w. TestPortMatchesUpstream holds every
// copied function to its pinned source, and TestMatchGrid holds the copy to
// upstream's recorded answers (testdata/match.golden).

import (
	"fmt"
	"slices"
	"strings"

	panosVersion "github.com/MaineK00n/go-paloalto-version/pan-os"
	version "github.com/hashicorp/go-version"
	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/matching"
	"github.com/knqyf263/go-cpe/naming"
	rpmver "github.com/knqyf263/go-rpm-version"
	"github.com/vulsio/go-cve-dictionary/models"
)

func makeVersionConstraint(cpeBase models.CpeBase) (string, error) {
	constraints := []string{}
	if cpeBase.VersionStartIncluding != "" {
		_, err := version.NewSemver(cpeBase.VersionStartIncluding)
		if err != nil {
			return "", err
		}
		constraints = append(constraints, ">= "+cpeBase.VersionStartIncluding)
	}
	if cpeBase.VersionStartExcluding != "" {
		_, err := version.NewSemver(cpeBase.VersionStartExcluding)
		if err != nil {
			return "", err
		}
		constraints = append(constraints, "> "+cpeBase.VersionStartExcluding)
	}
	if cpeBase.VersionEndIncluding != "" {
		_, err := version.NewSemver(cpeBase.VersionEndIncluding)
		if err != nil {
			return "", err
		}
		constraints = append(constraints, "<= "+cpeBase.VersionEndIncluding)
	}
	if cpeBase.VersionEndExcluding != "" {
		_, err := version.NewSemver(cpeBase.VersionEndExcluding)
		if err != nil {
			return "", err
		}
		constraints = append(constraints, "< "+cpeBase.VersionEndExcluding)
	}
	return strings.Join(constraints, ", "), nil
}

func samePartVendorProduct(cpeA, cpeB string) (bool, error) {
	a, err := naming.UnbindURI(cpeA)
	if err != nil {
		return false, fmt.Errorf("Failed to unbind. CPE: %s. err: %w", cpeA, err) //nolint:staticcheck // ST1005: upstream's wording
	}

	b, err := naming.UnbindURI(cpeB)
	if err != nil {
		return false, fmt.Errorf("Failed to unbind. CPE: %s. err: %w", cpeB, err) //nolint:staticcheck // ST1005: upstream's wording
	}

	if a.Get(common.AttributePart) == b.Get(common.AttributePart) &&
		a.Get(common.AttributeVendor) == b.Get(common.AttributeVendor) &&
		a.Get(common.AttributeProduct) == b.Get(common.AttributeProduct) {
		return true, nil
	}
	return false, nil
}

func cpeMatch(specifiedURI string, cpeBase models.CpeBase) (isExactVerMatch, isRoughVerMatch, isVendorProductMatch bool, err error) {
	specified, err := naming.UnbindURI(specifiedURI)
	if err != nil {
		return false, false, false, fmt.Errorf("Failed to unbind. CPE: %s. err: %w", specifiedURI, err) //nolint:staticcheck // ST1005: upstream's wording
	}

	cpeBaseWfn, err := naming.UnbindURI(cpeBase.URI)
	if err != nil {
		return false, false, false, fmt.Errorf("Failed to unbind. CPE: %s. err: %w", cpeBase.URI, err) //nolint:staticcheck // ST1005: upstream's wording
	}

	if cpeBaseWfn.Get(common.AttributePart) != specified.Get(common.AttributePart) ||
		cpeBaseWfn.Get(common.AttributeVendor) != specified.Get(common.AttributeVendor) ||
		cpeBaseWfn.Get(common.AttributeProduct) != specified.Get(common.AttributeProduct) {
		return false, false, false, nil
	}

	specifiedVer := specified.GetString(common.AttributeVersion)
	switch specifiedVer {
	case "NA", "ANY":
		if err := cpeBaseWfn.Set(common.AttributeVersion, nil); err != nil {
			return false, false, false, err
		}
		return false, false, isSuperORSubset(cpeBaseWfn, specified), nil
	}

	if matching.IsEqual(specified, cpeBaseWfn) {
		return true, false, false, nil
	}

	if cpeBaseWfn.GetString(common.AttributeVersion) == "NA" {
		return false, false, true, nil
	}

	switch cpeBaseWfn.GetString(common.AttributeVendor) {
	case "paloaltonetworks":
		switch cpeBaseWfn.GetString(common.AttributeProduct) {
		case "pan\\-os":
			if matchPANOSVer(func() string {
				switch u := specified.GetString(common.AttributeUpdate); u {
				case "NA", "ANY":
					return strings.ReplaceAll(specifiedVer, "\\", "")
				default:
					return fmt.Sprintf("%s-%s", strings.ReplaceAll(specifiedVer, "\\", ""), u)
				}
			}(), cpeBase) {
				return isSuperORSubset(cpeBaseWfn, specified), false, false, nil
			}
		default:
			ok, err := matchSemver(specifiedVer, cpeBase)
			if err != nil {
				// version range specified in cpeBase are not defined as semver style
				// So, we assume it is in rpm format and try to check the version.
				// False positives will occur if they do not fit into the rpm version comparison method.
				if ok := matchRpmVer(specifiedVer, cpeBase); ok {
					return false, isSuperORSubset(cpeBaseWfn, specified), false, nil
				}
			}
			if ok {
				return isSuperORSubset(cpeBaseWfn, specified), false, false, nil
			}
		}
	default:
		ok, err := matchSemver(specifiedVer, cpeBase)
		if err != nil {
			// version range specified in cpeBase are not defined as semver style
			// So, we assume it is in rpm format and try to check the version.
			// False positives will occur if they do not fit into the rpm version comparison method.
			if ok := matchRpmVer(specifiedVer, cpeBase); ok {
				return false, isSuperORSubset(cpeBaseWfn, specified), false, nil
			}
		}
		if ok {
			return isSuperORSubset(cpeBaseWfn, specified), false, false, nil
		}
	}

	// If the specified version is not as a range, but as a fixed value
	//
	// return true in this case:
	// - config.toml:  	"cpe:/a:apache:cordova:5.1.1::~~~iphone_os~~",
	// - AffectedCPEInNVD:    "cpe:/a:apache:cordova:5.1.1",
	//
	// In this case, target_sw does not match and returns false
	// - config.toml:  	"cpe:/a:apache:cordova:5.1.1::~~~iphone_os~~",
	// - AffectedCPEInNVD:    "cpe:/a:apache:cordova:5.1.1::~~~android~~",
	if specified.GetString(common.AttributeVersion) != cpeBaseWfn.GetString(common.AttributeVersion) {
		return false, false, false, nil
	}
	return isSuperORSubset(cpeBaseWfn, specified), false, false, nil
}

func matchSemver(specifiedVer string, cpeBase models.CpeBase) (ok bool, err error) {
	constraintStr, err := makeVersionConstraint(cpeBase)
	if err != nil {
		return false, err
	}
	if constraintStr == "" {
		return false, nil
	}

	constraints, err := version.NewConstraint(constraintStr)
	if err != nil {
		return false, err
	}
	specifiedVer = strings.ReplaceAll(specifiedVer, `\`, "")
	v, err := version.NewSemver(specifiedVer)
	if err != nil {
		return false, err
	}
	ok = constraints.Check(v)
	return
}

func matchRpmVer(specifiedVer string, cpeBase models.CpeBase) bool {
	specified := rpmver.NewVersion(specifiedVer)

	// verStart <= specified
	if cpeBase.VersionStartIncluding != "" {
		ver := rpmver.NewVersion(cpeBase.VersionStartIncluding)
		if !specified.Equal(ver) && specified.LessThan(ver) {
			return false
		}
	}
	// verStart < specified
	if cpeBase.VersionStartExcluding != "" {
		ver := rpmver.NewVersion(cpeBase.VersionStartExcluding)
		if specified.Equal(ver) || specified.LessThan(ver) {
			return false
		}
	}
	// specified <= verEnd
	if cpeBase.VersionEndIncluding != "" {
		ver := rpmver.NewVersion(cpeBase.VersionEndIncluding)
		if !specified.Equal(ver) && ver.LessThan(specified) {
			return false
		}
	}
	// specified < verEnd
	if cpeBase.VersionEndExcluding != "" {
		ver := rpmver.NewVersion(cpeBase.VersionEndExcluding)
		if specified.Equal(ver) || ver.LessThan(specified) {
			return false
		}
	}
	return true
}

func matchPANOSVer(specifiedVer string, cpeBase models.CpeBase) bool {
	if cpeBase.VersionStartIncluding == "" && cpeBase.VersionStartExcluding == "" && cpeBase.VersionEndIncluding == "" && cpeBase.VersionEndExcluding == "" {
		return false
	}

	specified, err := panosVersion.NewVersion(specifiedVer)
	if err != nil {
		return false
	}

	if cpeBase.VersionStartIncluding != "" {
		ver, err := panosVersion.NewVersion(cpeBase.VersionStartIncluding)
		if err != nil {
			return false
		}
		switch specified.Compare(ver) {
		case -1:
			return false
		default:
		}
	}

	if cpeBase.VersionStartExcluding != "" {
		ver, err := panosVersion.NewVersion(cpeBase.VersionStartExcluding)
		if err != nil {
			return false
		}
		switch specified.Compare(ver) {
		case -1, 0:
			return false
		default:
		}
	}

	if cpeBase.VersionEndIncluding != "" {
		ver, err := panosVersion.NewVersion(cpeBase.VersionEndIncluding)
		if err != nil {
			return false
		}
		switch specified.Compare(ver) {
		case +1:
			return false
		default:
		}
	}

	if cpeBase.VersionEndExcluding != "" {
		ver, err := panosVersion.NewVersion(cpeBase.VersionEndExcluding)
		if err != nil {
			return false
		}
		switch specified.Compare(ver) {
		case +1, 0:
			return false
		default:
		}
	}

	return true
}

func isSuperORSubset(source, target common.WellFormedName) bool {
	anyval, _ := common.NewLogicalValue("ANY")
	_ = target.Set(common.AttributeVersion, anyval)
	_ = source.Set(common.AttributeVersion, anyval)
	if matching.IsSuperset(source, target) {
		return true
	}
	if matching.IsSubset(source, target) {
		return true
	}
	return false
}

func filterByCpeURI(uri string, d *models.CveDetail) error {
	if d == nil {
		return nil
	}

	nvds := slices.Clone(d.Nvds)
	d.Nvds = []models.Nvd{}
	for _, nvd := range nvds {
		for _, cpe := range nvd.Cpes {
			isExactMatch, isRoughMatch, isVendorProductMatch, _ := cpeMatch(uri, cpe.CpeBase)
			if isExactMatch {
				nvd.DetectionMethod = models.NvdExactVersionMatch
			} else if isRoughMatch {
				nvd.DetectionMethod = models.NvdRoughVersionMatch
			} else if isVendorProductMatch {
				nvd.DetectionMethod = models.NvdVendorProductMatch
			}
			if isExactMatch || isRoughMatch || isVendorProductMatch {
				d.Nvds = append(d.Nvds, nvd)
				break
			}
		}
	}

	fortinets := slices.Clone(d.Fortinets)
	d.Fortinets = []models.Fortinet{}
	for _, fortinet := range fortinets {
		for _, cpe := range fortinet.Cpes {
			isExactMatch, isRoughMatch, isVendorProductMatch, _ := cpeMatch(uri, cpe.CpeBase)
			if isExactMatch {
				fortinet.DetectionMethod = models.FortinetExactVersionMatch
			} else if isRoughMatch {
				fortinet.DetectionMethod = models.FortinetRoughVersionMatch
			} else if isVendorProductMatch {
				fortinet.DetectionMethod = models.FortinetVendorProductMatch
			}
			if isExactMatch || isRoughMatch || isVendorProductMatch {
				d.Fortinets = append(d.Fortinets, fortinet)
				break
			}
		}
	}

	paloaltos := slices.Clone(d.Paloaltos)
	d.Paloaltos = []models.Paloalto{}
	for _, paloalto := range paloaltos {
		for _, product := range paloalto.Affected {
			isExactMatch, isRoughMatch, isVendorProductMatch, _ := cpeMatch(uri, product.CpeBase)
			if isExactMatch {
				paloalto.DetectionMethod = models.PaloaltoExactVersionMatch
			} else if isRoughMatch {
				paloalto.DetectionMethod = models.PaloaltoRoughVersionMatch
			} else if isVendorProductMatch {
				paloalto.DetectionMethod = models.PaloaltoVendorProductMatch
			}
			if isExactMatch || isRoughMatch || isVendorProductMatch {
				d.Paloaltos = append(d.Paloaltos, paloalto)
				break
			}
		}
	}

	ciscos := slices.Clone(d.Ciscos)
	d.Ciscos = []models.Cisco{}
	for _, cisco := range ciscos {
		for _, product := range cisco.Affected {
			isExactMatch, isRoughMatch, isVendorProductMatch, err := cpeMatch(uri, product.CpeBase)
			if err != nil {
				continue
			}
			if isExactMatch {
				cisco.DetectionMethod = models.CiscoExactVersionMatch
			} else if isRoughMatch {
				cisco.DetectionMethod = models.CiscoRoughVersionMatch
			} else if isVendorProductMatch {
				cisco.DetectionMethod = models.CiscoVendorProductMatch
			}
			if isExactMatch || isRoughMatch || isVendorProductMatch {
				d.Ciscos = append(d.Ciscos, cisco)
				break
			}
		}
	}

	vulnchecks := slices.Clone(d.Vulnchecks)
	d.Vulnchecks = []models.Vulncheck{}
	for _, vulncheck := range vulnchecks {
		for _, cpe := range vulncheck.Cpes {
			// The affected configuration data provided by VulnCheck is largely generated through automated processing and is therefore not as accurate as that from more verified data sources such as the NVD.
			// Therefore, when affected configurations are defined for the same `part`, `vendor`, and `product` in more reliable data sources such as the NVD, we disregard the data from VulnCheck.
			if isCpeURIAlsoDefinedInVerifiedDataSource(cpe.URI, nvds, fortinets, paloaltos, ciscos) {
				continue
			}

			isExactMatch, isRoughMatch, isVendorProductMatch, _ := cpeMatch(uri, cpe.CpeBase)
			if isExactMatch {
				vulncheck.DetectionMethod = models.VulncheckExactVersionMatch
			} else if isRoughMatch {
				vulncheck.DetectionMethod = models.VulncheckRoughVersionMatch
			} else if isVendorProductMatch {
				vulncheck.DetectionMethod = models.VulncheckVendorProductMatch
			}
			if isExactMatch || isRoughMatch || isVendorProductMatch {
				d.Vulnchecks = append(d.Vulnchecks, vulncheck)
				break
			}
		}
	}

	jvns := slices.Clone(d.Jvns)
	d.Jvns = []models.Jvn{}
	for _, jvn := range jvns {
		for _, cpe := range jvn.Cpes {
			// JVN does not provide version information, which results in coarse detection accuracy.
			// Therefore, when affected configurations are defined for the same `part`, `vendor`, and `product` in more reliable data sources such as the NVD, we disregard the data from JVN.
			if isCpeURIAlsoDefinedInVerifiedDataSource(cpe.URI, nvds, fortinets, paloaltos, ciscos) {
				continue
			}
			matched, err := samePartVendorProduct(uri, cpe.URI)
			if err != nil {
				continue
			}
			if matched {
				jvn.DetectionMethod = models.JvnVendorProductMatch
				d.Jvns = append(d.Jvns, jvn)
				break
			}
		}
	}

	return nil
}

func isCpeURIAlsoDefinedInVerifiedDataSource(cpeURI string, nvds []models.Nvd, fortinets []models.Fortinet, paloaltos []models.Paloalto, ciscos []models.Cisco) bool {
	for _, nvd := range nvds {
		for _, nvdCpe := range nvd.Cpes {
			ok, err := samePartVendorProduct(nvdCpe.URI, cpeURI)
			if err != nil {
				continue
			}
			if ok {
				return true
			}
		}
	}
	for _, fortinet := range fortinets {
		for _, fortinetCpe := range fortinet.Cpes {
			ok, err := samePartVendorProduct(fortinetCpe.URI, cpeURI)
			if err != nil {
				continue
			}
			if ok {
				return true
			}
		}
	}
	for _, paloalto := range paloaltos {
		for _, product := range paloalto.Affected {
			ok, err := samePartVendorProduct(product.URI, cpeURI)
			if err != nil {
				continue
			}
			if ok {
				return true
			}
		}
	}
	for _, cisco := range ciscos {
		for _, product := range cisco.Affected {
			ok, err := samePartVendorProduct(product.URI, cpeURI)
			if err != nil {
				continue
			}
			if ok {
				return true
			}
		}
	}
	return false
}
