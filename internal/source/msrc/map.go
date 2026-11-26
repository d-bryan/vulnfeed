package msrc

import (
	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"
)

// mapVulnerability maps upstream's record to our DTO, field for field and
// in upstream's order. A nil list stays nil (design D10).
func mapVulnerability(v *vulnmodel.Vulnerability) MsrcVulnerability {
	out := MsrcVulnerability{
		CveID:         v.CVEID,
		Title:         v.Title,
		Description:   v.Description,
		Faqs:          v.FAQs,
		Tag:           v.Tag,
		Cna:           v.CNA,
		ExploitStatus: v.ExploitStatus,
		Mitigation:    v.Mitigation,
		Workaround:    v.Workaround,
		URL:           v.URL,
	}
	if v.Products != nil {
		out.Products = make([]MsrcProduct, len(v.Products))
		for i := range v.Products {
			out.Products[i] = mapProduct(&v.Products[i])
		}
	}
	if v.Acknowledgments != nil {
		out.Acknowledgments = make([]MsrcAcknowledgment, len(v.Acknowledgments))
		for i, a := range v.Acknowledgments {
			out.Acknowledgments[i] = MsrcAcknowledgment{Name: a.Name, URL: a.URL}
		}
	}
	if v.Revisions != nil {
		out.Revisions = make([]MsrcRevision, len(v.Revisions))
		for i, r := range v.Revisions {
			out.Revisions[i] = MsrcRevision{Number: r.Number, Date: r.Date, Description: r.Description}
		}
	}
	return out
}

func mapProduct(p *vulnmodel.Product) MsrcProduct {
	out := MsrcProduct{ProductID: p.ProductID, Name: p.Name, Impact: p.Impact, Severity: p.Severity}
	if p.ScoreSet != nil {
		out.ScoreSet = &MsrcScoreSet{BaseScore: p.ScoreSet.BaseScore, TemporalScore: p.ScoreSet.TemporalScore, Vector: p.ScoreSet.Vector}
	}
	if p.KBs != nil {
		out.Kbs = make([]MsrcKb, len(p.KBs))
		for i, k := range p.KBs {
			out.Kbs[i] = MsrcKb{
				Article:         k.Article,
				RestartRequired: k.RestartRequired,
				SubType:         k.SubType,
				FixedBuild:      k.FixedBuild,
				ArticleURL:      k.ArticleURL,
				DownloadURL:     k.DownloadURL,
			}
		}
	}
	return out
}

// mapSupersedence builds the DTO from a stored row: the KB and its
// successors, which upstream's build makes transitive (design D10, O3).
func mapSupersedence(kbID string, successors []string) KbSupersedence {
	return KbSupersedence{KbID: kbID, SupersededBy: KbSupersededBy{KbIDs: successors}}
}
