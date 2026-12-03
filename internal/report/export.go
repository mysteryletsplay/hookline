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
		{"Reported as suspicious", fmt.Sprintf("%d (%s)", s.EmailReported, rate(s.EmailReported))},
		{"Errors", fmt.Sprintf("%d (%s)", s.Error, rate(s.Error))},
	}
}

// CampaignPDF renders a single-campaign report as a PDF: a funnel-stats
// summary, a department/position breakdown, the per-recipient results
// table, and the event timeline.
func CampaignPDF(summary models.CampaignSummary, results models.CampaignResults, positions []models.PositionStats) ([]byte, error) {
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

	if len(positions) > 0 {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.CellFormat(0, 8, "By department / position", "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "B", 9)
		pdf.SetFillColor(230, 230, 230)
		for _, h := range []string{"Position", "Total", "Sent", "Opened", "Clicked", "Submitted", "Reported"} {
			w := 25.0
			if h == "Position" {
				w = 45.0
			}
			pdf.CellFormat(w, 7, h, "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetFont("Helvetica", "", 9)
		for _, p := range positions {
			s := p.Stats
			pdf.CellFormat(45, 6, tr(p.Position), "1", 0, "L", false, 0, "")
			for _, v := range []int64{s.Total, s.EmailsSent, s.OpenedEmail, s.ClickedLink, s.SubmittedData, s.EmailReported} {
				pdf.CellFormat(25, 6, fmt.Sprintf("%d", v), "1", 0, "C", false, 0, "")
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
		{"Email", 70}, {"Status", 35}, {"Reported", 20}, {"Sent", 32}, {"Last updated", 33},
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
		pdf.CellFormat(70, 6, tr(r.Email), "1", 0, "L", false, 0, "")
		pdf.CellFormat(35, 6, tr(r.Status), "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 6, reported, "1", 0, "C", false, 0, "")
		pdf.CellFormat(32, 6, r.SendDate.Format("2006-01-02 15:04"), "1", 0, "L", false, 0, "")
		pdf.CellFormat(33, 6, r.ModifiedDate.Format("2006-01-02 15:04"), "1", 0, "L", false, 0, "")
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
func CampaignExcel(summary models.CampaignSummary, results models.CampaignResults, positions []models.PositionStats) ([]byte, error) {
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

	if len(positions) > 0 {
		const posSheet = "By Position"
		if _, err := f.NewSheet(posSheet); err != nil {
			return nil, err
		}
		headers := []string{"Position", "Total", "Sent", "Opened", "Clicked", "Submitted", "Reported", "Error"}
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(posSheet, cell, h)
		}
		for i, p := range positions {
			r := i + 2
			s := p.Stats
			values := []interface{}{p.Position, s.Total, s.EmailsSent, s.OpenedEmail, s.ClickedLink, s.SubmittedData, s.EmailReported, s.Error}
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
	for i, h := range []string{"Email", "First name", "Last name", "Position", "Status", "Reported", "Send date", "Last updated"} {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(resultsSheet, cell, h)
	}
	for i, r := range results.Results {
		row := i + 2
		values := []interface{}{
			r.Email, r.FirstName, r.LastName, r.Position, r.Status, r.Reported,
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
