package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"io"
	"strings"

	check "gopkg.in/check.v1"
)

// officeFile builds a minimal Office Open XML archive from name → content.
func officeFile(ch *check.C, parts map[string]string) string {
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	for name, content := range parts {
		f, err := w.Create(name)
		ch.Assert(err, check.Equals, nil)
		_, err = f.Write([]byte(content))
		ch.Assert(err, check.Equals, nil)
	}
	ch.Assert(w.Close(), check.Equals, nil)
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

// readPart returns one part of an Office archive.
func readPart(ch *check.C, r io.Reader, name string) string {
	b, err := io.ReadAll(r)
	ch.Assert(err, check.Equals, nil)
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	ch.Assert(err, check.Equals, nil)
	for _, f := range z.File {
		if f.Name == name {
			rc, err := f.Open()
			ch.Assert(err, check.Equals, nil)
			defer rc.Close()
			out, err := io.ReadAll(rc)
			ch.Assert(err, check.Equals, nil)
			return string(out)
		}
	}
	ch.Fatalf("part %s not found", name)
	return ""
}

func attachmentContext(ch *check.C) PhishingTemplateContext {
	ptx, err := NewPhishingTemplateContext(ValidationContext{FromAddress: "it@example.com", BaseURL: "http://phish.local/landing?lang=de"},
		BaseRecipient{Email: "anna@example.com", FirstName: "Anna"}, "abc1234")
	ch.Assert(err, check.Equals, nil)
	return ptx
}

func (s *ModelsSuite) TestAttachmentTrackingURLInContext(ch *check.C) {
	ptx := attachmentContext(ch)
	// Below the campaign URL's path, with its query, like the tracking pixel.
	ch.Assert(ptx.AttachmentTrackingURL, check.Equals, "http://phish.local/landing/track/attachment?lang=de&rid=abc1234")
}

// Excel stores a linked picture as an external relationship of the drawing.
// The address it was inserted with is replaced by the recipient's.
func (s *ModelsSuite) TestAttachmentTrackingURLReplacedInExcel(ch *check.C) {
	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="https://hookline.example.com/track/attachment" TargetMode="External"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="HTTPS://other.example.com/landing/track/attachment/?rid=preview&amp;x=1" TargetMode="External"/>` +
		`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="https://cdn.example.com/track/attachment.png" TargetMode="External"/>` +
		`<Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://www.example.com/" TargetMode="External"/>` +
		`</Relationships>`
	a := Attachment{Name: "Gehaltsliste.xlsx", Content: officeFile(ch, map[string]string{
		"xl/drawings/_rels/drawing1.xml.rels": rels,
		"xl/media/image1.png":                 "\x89PNG binary https://hookline.example.com/track/attachment",
	})}
	r, err := a.ApplyTemplate(attachmentContext(ch))
	ch.Assert(err, check.Equals, nil)
	b, _ := io.ReadAll(r)
	got := readPart(ch, bytes.NewReader(b), "xl/drawings/_rels/drawing1.xml.rels")
	want := `Target="http://phish.local/landing/track/attachment?lang=de&amp;rid=abc1234"`
	ch.Assert(strings.Count(got, want), check.Equals, 2)
	// Other addresses stay as they are, also one that only looks alike.
	ch.Assert(strings.Contains(got, "https://cdn.example.com/track/attachment.png"), check.Equals, true)
	ch.Assert(strings.Contains(got, `Target="https://www.example.com/"`), check.Equals, true)
	// Binary parts are not touched.
	ch.Assert(readPart(ch, bytes.NewReader(b), "xl/media/image1.png"), check.Equals, "\x89PNG binary https://hookline.example.com/track/attachment")
}

// Word stores the variable URL encoded in an INCLUDEPICTURE field, in
// either case.
func (s *ModelsSuite) TestAttachmentTrackingVariableInWord(ch *check.C) {
	doc := `<w:document><w:body><w:p><w:r><w:instrText> INCLUDEPICTURE "%7B%7B.AttachmentTrackingURL%7D%7D" \d </w:instrText></w:r></w:p>` +
		`<w:p><w:r><w:instrText> INCLUDEPICTURE "{{.AttachmentTrackingURL}}" \d </w:instrText></w:r></w:p></w:body></w:document>`
	a := Attachment{Name: "Rechnung.docx", Content: officeFile(ch, map[string]string{"word/document.xml": doc})}
	r, err := a.ApplyTemplate(attachmentContext(ch))
	ch.Assert(err, check.Equals, nil)
	got := readPart(ch, r, "word/document.xml")
	ch.Assert(strings.Count(got, `INCLUDEPICTURE "http://phish.local/landing/track/attachment?lang=de&amp;rid=abc1234"`), check.Equals, 2)
}

// A macro file reads the per-recipient address from a plain XML part (a
// defined name here); it is rewritten like any other, and the binary macro
// project is copied through untouched.
func (s *ModelsSuite) TestAttachmentTrackingInMacroWorkbook(ch *check.C) {
	book := `<workbook><definedNames><definedName name="hlTrack">"https://x.example/track/attachment?rid=preview"</definedName></definedNames></workbook>`
	a := Attachment{Name: "Gehalt.xlsm", Content: officeFile(ch, map[string]string{
		"xl/workbook.xml":   book,
		"xl/vbaProject.bin": "\x00macro-bytes https://x.example/track/attachment",
	})}
	r, err := a.ApplyTemplate(attachmentContext(ch))
	ch.Assert(err, check.Equals, nil)
	b, _ := io.ReadAll(r)
	got := readPart(ch, bytes.NewReader(b), "xl/workbook.xml")
	ch.Assert(strings.Contains(got, `"http://phish.local/landing/track/attachment?lang=de&amp;rid=abc1234"`), check.Equals, true)
	// The compiled macro is binary; it is not an XML part, so it is left as is.
	ch.Assert(readPart(ch, bytes.NewReader(b), "xl/vbaProject.bin"), check.Equals, "\x00macro-bytes https://x.example/track/attachment")
}

func (s *ModelsSuite) TestAttachmentTrackingURLInText(ch *check.C) {
	a := Attachment{Name: "info.txt", Content: base64.StdEncoding.EncodeToString([]byte("Bild: https://x.example/track/attachment?rid=preview\n"))}
	r, err := a.ApplyTemplate(attachmentContext(ch))
	ch.Assert(err, check.Equals, nil)
	b, _ := io.ReadAll(r)
	ch.Assert(string(b), check.Equals, "Bild: http://phish.local/landing/track/attachment?lang=de&rid=abc1234\n")
}

// Opening the attachment without clicking is a failure, for the person and
// for the department.
func (s *ModelsSuite) TestAnalyticsCountsAttachmentOpens(ch *check.C) {
	c := s.createCampaign(ch)
	set := func(email, status string, attachment bool) {
		ch.Assert(db.Table("results").Where("campaign_id = ? AND email = ?", c.Id, email).
			Updates(map[string]interface{}{"status": status, "attachment_opened": attachment, "position": "Finance"}).Error, check.Equals, nil)
	}
	set("test1@example.com", EventOpened, true)  // attachment only
	set("test2@example.com", EventClicked, true) // click and attachment
	set("test3@example.com", EventOpened, false)
	set("test4@example.com", EventSent, false)

	a, err := GetOrganizationAnalytics(c.OrganizationId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(a.Outcomes.AttachmentOpened, check.Equals, int64(2))
	ch.Assert(a.Outcomes.Clicked, check.Equals, int64(1))
	ch.Assert(a.Outcomes.Failed(), check.Equals, int64(2))
	ch.Assert(a.Risk, check.Equals, RiskSummary{High: 0, Medium: 2, Low: 2})
	ch.Assert(a.Positions[0].FailureRate, check.Equals, 50.0)
	for _, p := range a.Recipients {
		if p.Email == "test1@example.com" {
			ch.Assert(p.Risk, check.Equals, RiskMedium)
			ch.Assert(p.AttachmentOpened, check.Equals, 1)
			ch.Assert(p.LastFailure, check.NotNil)
		}
	}
	// Another organization sees none of it.
	other, err := GetOrganizationAnalytics(c.OrganizationId + 1000)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(other.Outcomes.AttachmentOpened, check.Equals, int64(0))

	// The campaign stats count it beside the funnel.
	stats, err := getCampaignStats(c.Id)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(stats.AttachmentOpened, check.Equals, int64(2))
	ch.Assert(stats.OpenedEmail, check.Equals, int64(3))
}
