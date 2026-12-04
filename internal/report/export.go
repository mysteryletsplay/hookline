// Package report renders a campaign's results and funnel statistics as
// downloadable PDF and Excel files, for the reporting/analytics views.
//
// It depends only on the plain data structs already returned by the
// existing campaign API (models.CampaignSummary, models.CampaignResults,
// []models.PositionStats) rather than on *models.Campaign directly, so
// rendering stays decoupled from how that data is fetched or scoped.
package report

import (
	"bytes"
	"fmt"

	"github.com/hookline/hookline/internal/models"
	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

const dateLayout = "2006-01-02 15:04:05 MST"

// PhishScale is the NIST Phish Scale part of a report: the rating of the
// campaign itself and the trend across the campaigns of its organization.
// Both may be empty.
type PhishScale struct {
	Rating models.PhishScaleResult
	Trend  []models.PhishScaleTrendEntry
}

var premiseLabels = map[string]string{
	models.PremiseAlignmentHigh:   "High",
	models.PremiseAlignmentMedium: "Medium",
	models.PremiseAlignmentLow:    "Low",
}

var cueBandLabels = map[string]string{
	models.CueBandFew:  "few (1-8)",
	models.CueBandSome: "some (9-14)",
	models.CueBandMany: "many (15+)",
}

// orDash returns s, or a dash for an empty value.
func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// phishScaleRows are the label/value lines describing the rating of the
// campaign.
func phishScaleRows(r models.PhishScaleResult) [][2]string {
	if !r.Assessed {
		return [][2]string{{"Detection difficulty", "Not rated"}}
	}
	cues := fmt.Sprintf("%d", r.CueCount)
	if band := cueBandLabels[r.CueBand]; band != "" {
		cues = fmt.Sprintf("%d - %s", r.CueCount, band)
	}
	return [][2]string{
		{"Detection difficulty", orDash(r.DifficultyLabel)},
		{"Cues in the email", cues},
		{"Premise alignment", orDash(premiseLabels[r.PremiseAlignment])},
	}
}

var trendHeaders = []string{"Campaign", "Launched", "Difficulty", "Cues", "Premise", "Sent", "Clicked %", "Submitted %", "Reported %"}

// trendRow is one campaign of the trend as table cells, in the order of
// trendHeaders.
func trendRow(e models.PhishScaleTrendEntry) []string {
	difficulty, cues, premise := "Not rated", "-", "-"
	if e.Assessed {
		difficulty = orDash(e.DifficultyLabel)
		cues = fmt.Sprintf("%d", e.CueCount)
		premise = orDash(premiseLabels[e.PremiseAlignment])
	}
	return []string{
		e.Name, e.LaunchDate.Format("2006-01-02"), difficulty, cues, premise,
		fmt.Sprintf("%d", e.Stats.EmailsSent),
		fmt.Sprintf("%.1f", e.ClickRate), fmt.Sprintf("%.1f", e.SubmitRate), fmt.Sprintf("%.1f", e.ReportRate),
	}
}

func statsRows(s models.CampaignStats) [][2]string {
	rate := func(n int64) string {
		if s.Total == 0 {
			return "0%"
		}
		return fmt.Sprintf("%.1f%%", float64(n)/float64(s.Total)*100)
	}
	return [][2]string{
		{"Total recipients", fmt.Sprintf("%d", s.Total)},
		{"Emails sent", fmt.Sprintf("%d (%s)", s.EmailsSent, rate(s.EmailsSent))},
		{"Emails opened", fmt.Sprintf("%d (%s)", s.OpenedEmail, rate(s.OpenedEmail))},
		{"Links clicked", fmt.Sprintf("%d (%s)", s.ClickedLink, rate(s.ClickedLink))},
		{"Data submitted", fmt.Sprintf("%d (%s)", s.SubmittedData, rate(s.SubmittedData))},
		{"Attachments opened", fmt.Sprintf("%d (%s)", s.AttachmentOpened, rate(s.AttachmentOpened))},
		{"Reported as suspicious", fmt.Sprintf("%d (%s)", s.EmailReported, rate(s.EmailReported))},
		{"Errors", fmt.Sprintf("%d (%s)", s.Error, rate(s.Error))},
	}
}

// CampaignPDF renders a single-campaign report as a PDF: a funnel-stats
// summary, a department/position breakdown, the per-recipient results
// table, and the event timeline.
func CampaignPDF(summary models.CampaignSummary, results models.CampaignResults, positions []models.PositionStats, scale PhishScale) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()

	// The core Helvetica font only supports cp1252, so every piece of
	// dynamic text (campaign names, positions, recipient names, etc. can
	// contain German umlauts/ß) needs to go through this translator first.
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, tr(summary.Name), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(100, 100, 100)
	pdf.CellFormat(0, 6, tr(fmt.Sprintf("Status: %s  |  Launched: %s", summary.Status, summary.LaunchDate.Format(dateLayout))), "", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(0, 8, "Summary", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	for _, row := range statsRows(summary.Stats) {
		pdf.CellFormat(60, 7, row[0], "0", 0, "L", false, 0, "")
		pdf.CellFormat(0, 7, row[1], "0", 1, "L", false, 0, "")
	}
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(0, 8, "NIST Phish Scale", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	for _, row := range phishScaleRows(scale.Rating) {
		pdf.CellFormat(60, 7, row[0], "0", 0, "L", false, 0, "")
		pdf.CellFormat(0, 7, tr(row[1]), "0", 1, "L", false, 0, "")
	}
	if scale.Rating.Assessed && scale.Rating.Notes != "" {
		pdf.SetFont("Helvetica", "", 9)
		pdf.MultiCell(0, 5, tr("Notes: "+scale.Rating.Notes), "", "L", false)
	}
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(100, 100, 100)
	pdf.MultiCell(0, 4, "The difficulty rates how hard the email is to recognise as phishing for its audience. Read the click rate against it: few clicks on a least difficult email say less than few clicks on a very difficult one.", "", "L", false)
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(4)

	if len(scale.Trend) > 1 {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.CellFormat(0, 8, "Trend across campaigns", "", 1, "L", false, 0, "")
		widths := []float64{44, 19, 37, 10, 15, 11, 15, 15, 14}
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetFillColor(230, 230, 230)
		for i, h := range trendHeaders {
			pdf.CellFormat(widths[i], 7, h, "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)
		for _, e := range scale.Trend {
			style := ""
			if e.CampaignId == summary.Id {
				style = "B"
			}
			pdf.SetFont("Helvetica", style, 7)
			for i, v := range trendRow(e) {
				align := "C"
				if i == 0 {
					align = "L"
					if r := []rune(v); len(r) > 30 {
						v = string(r[:29]) + "..."
					}
				}
				pdf.CellFormat(widths[i], 6, tr(v), "1", 0, align, false, 0, "")
			}
			pdf.Ln(-1)
		}
		pdf.Ln(4)
	}

	if len(positions) > 0 {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.CellFormat(0, 8, "By department / position", "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "B", 9)
		pdf.SetFillColor(230, 230, 230)
		for _, h := range []string{"Position", "Total", "Sent", "Opened", "Clicked", "Submitted", "Attachment", "Reported"} {
			w := 20.0
			if h == "Position" {
				w = 40.0
			}
			pdf.CellFormat(w, 7, h, "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetFont("Helvetica", "", 9)
		for _, p := range positions {
			s := p.Stats
			pdf.CellFormat(40, 6, tr(p.Position), "1", 0, "L", false, 0, "")
			for _, v := range []int64{s.Total, s.EmailsSent, s.OpenedEmail, s.ClickedLink, s.SubmittedData, s.AttachmentOpened, s.EmailReported} {
				pdf.CellFormat(20, 6, fmt.Sprintf("%d", v), "1", 0, "C", false, 0, "")
			}
			pdf.Ln(-1)
		}
		pdf.Ln(4)
	}

	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(0, 8, "Recipients", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetFillColor(230, 230, 230)
	for _, h := range []struct {
		label string
		width float64
	}{
		{"Email", 56}, {"Status", 28}, {"Attachment", 20}, {"Reported", 18}, {"Sent", 29}, {"Last updated", 29},
	} {
		pdf.CellFormat(h.width, 7, h.label, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)
	pdf.SetFont("Helvetica", "", 8)
	for _, r := range results.Results {
		reported := ""
		if r.Reported {
			reported = "Yes"
		}
		attachment := ""
		if r.AttachmentOpened {
			attachment = "Opened"
		}
		pdf.CellFormat(56, 6, tr(r.Email), "1", 0, "L", false, 0, "")
		pdf.CellFormat(28, 6, tr(r.Status), "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 6, attachment, "1", 0, "C", false, 0, "")
		pdf.CellFormat(18, 6, reported, "1", 0, "C", false, 0, "")
		pdf.CellFormat(29, 6, r.SendDate.Format("2006-01-02 15:04"), "1", 0, "L", false, 0, "")
		pdf.CellFormat(29, 6, r.ModifiedDate.Format("2006-01-02 15:04"), "1", 0, "L", false, 0, "")
		pdf.Ln(-1)
	}
	pdf.Ln(4)

	if len(results.Events) > 0 {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.CellFormat(0, 8, "Timeline", "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		for _, e := range results.Events {
			pdf.CellFormat(40, 6, e.Time.Format("2006-01-02 15:04:05"), "0", 0, "L", false, 0, "")
			pdf.CellFormat(60, 6, tr(e.Email), "0", 0, "L", false, 0, "")
			pdf.CellFormat(0, 6, tr(e.Message), "0", 1, "L", false, 0, "")
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// CampaignExcel renders a single-campaign report as an .xlsx workbook with
// Summary, By Position, Recipients, and Timeline sheets.
func CampaignExcel(summary models.CampaignSummary, results models.CampaignResults, positions []models.PositionStats, scale PhishScale) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	const summarySheet = "Summary"
	f.SetSheetName("Sheet1", summarySheet)
	f.SetCellValue(summarySheet, "A1", "Campaign")
	f.SetCellValue(summarySheet, "B1", summary.Name)
	f.SetCellValue(summarySheet, "A2", "Status")
	f.SetCellValue(summarySheet, "B2", summary.Status)
	f.SetCellValue(summarySheet, "A3", "Launched")
	f.SetCellValue(summarySheet, "B3", summary.LaunchDate.Format(dateLayout))
	row := 5
	for _, r := range statsRows(summary.Stats) {
		f.SetCellValue(summarySheet, fmt.Sprintf("A%d", row), r[0])
		f.SetCellValue(summarySheet, fmt.Sprintf("B%d", row), r[1])
		row++
	}
	row++
	f.SetCellValue(summarySheet, fmt.Sprintf("A%d", row), "NIST Phish Scale")
	row++
	for _, r := range phishScaleRows(scale.Rating) {
		f.SetCellValue(summarySheet, fmt.Sprintf("A%d", row), r[0])
		f.SetCellValue(summarySheet, fmt.Sprintf("B%d", row), r[1])
		row++
	}
	if scale.Rating.Assessed && scale.Rating.Notes != "" {
		f.SetCellValue(summarySheet, fmt.Sprintf("A%d", row), "Notes")
		f.SetCellValue(summarySheet, fmt.Sprintf("B%d", row), scale.Rating.Notes)
	}

	if scale.Rating.Assessed {
		const cueSheet = "Phish Scale"
		if _, err := f.NewSheet(cueSheet); err != nil {
			return nil, err
		}
		for i, h := range []string{"Category", "Cue", "Count"} {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(cueSheet, cell, h)
		}
		for i, c := range scale.Rating.Catalog {
			values := []interface{}{c.Category, c.Name, scale.Rating.Cues[c.Key]}
			for col, v := range values {
				cell, _ := excelize.CoordinatesToCellName(col+1, i+2)
				f.SetCellValue(cueSheet, cell, v)
			}
		}
	}

	if len(scale.Trend) > 0 {
		const trendSheet = "Trend"
		if _, err := f.NewSheet(trendSheet); err != nil {
			return nil, err
		}
		for i, h := range trendHeaders {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(trendSheet, cell, h)
		}
		for i, e := range scale.Trend {
			difficulty, premise := "Not rated", ""
			var cues interface{} = ""
			if e.Assessed {
				difficulty, premise, cues = e.DifficultyLabel, premiseLabels[e.PremiseAlignment], e.CueCount
			}
			values := []interface{}{
				e.Name, e.LaunchDate.Format("2006-01-02"), difficulty, cues, premise,
				e.Stats.EmailsSent, e.ClickRate, e.SubmitRate, e.ReportRate,
			}
			for col, v := range values {
				cell, _ := excelize.CoordinatesToCellName(col+1, i+2)
				f.SetCellValue(trendSheet, cell, v)
			}
		}
	}

	if len(positions) > 0 {
		const posSheet = "By Position"
		if _, err := f.NewSheet(posSheet); err != nil {
			return nil, err
		}
		headers := []string{"Position", "Total", "Sent", "Opened", "Clicked", "Submitted", "Attachment opened", "Reported", "Error"}
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(posSheet, cell, h)
		}
		for i, p := range positions {
			r := i + 2
			s := p.Stats
			values := []interface{}{p.Position, s.Total, s.EmailsSent, s.OpenedEmail, s.ClickedLink, s.SubmittedData, s.AttachmentOpened, s.EmailReported, s.Error}
			for c, v := range values {
				cell, _ := excelize.CoordinatesToCellName(c+1, r)
				f.SetCellValue(posSheet, cell, v)
			}
		}
	}

	const resultsSheet = "Recipients"
	if _, err := f.NewSheet(resultsSheet); err != nil {
		return nil, err
	}
	for i, h := range []string{"Email", "First name", "Last name", "Position", "Status", "Attachment opened", "Reported", "Send date", "Last updated"} {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(resultsSheet, cell, h)
	}
	for i, r := range results.Results {
		row := i + 2
		values := []interface{}{
			r.Email, r.FirstName, r.LastName, r.Position, r.Status, r.AttachmentOpened, r.Reported,
			r.SendDate.Format(dateLayout), r.ModifiedDate.Format(dateLayout),
		}
		for c, v := range values {
			cell, _ := excelize.CoordinatesToCellName(c+1, row)
			f.SetCellValue(resultsSheet, cell, v)
		}
	}

	if len(results.Events) > 0 {
		const timelineSheet = "Timeline"
		if _, err := f.NewSheet(timelineSheet); err != nil {
			return nil, err
		}
		for i, h := range []string{"Time", "Email", "Message"} {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(timelineSheet, cell, h)
		}
		for i, e := range results.Events {
			row := i + 2
			values := []interface{}{e.Time.Format(dateLayout), e.Email, e.Message}
			for c, v := range values {
				cell, _ := excelize.CoordinatesToCellName(c+1, row)
				f.SetCellValue(timelineSheet, cell, v)
			}
		}
	}

	f.SetActiveSheet(0)
	var buf bytes.Buffer
	if _, err := f.WriteTo(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
