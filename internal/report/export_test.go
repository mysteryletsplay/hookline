package report

import (
	"bytes"
	"testing"
	"time"

	"github.com/hookline/hookline/internal/models"
	"github.com/xuri/excelize/v2"
)

func sampleData() (models.CampaignSummary, models.CampaignResults, []models.PositionStats) {
	summary := models.CampaignSummary{
		Id:         1,
		Name:       "Gehaltsabrechnung Q3 (Finanzabteilung)",
		Status:     "Completed",
		LaunchDate: time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC),
		Stats: models.CampaignStats{
			Total: 4, EmailsSent: 4, OpenedEmail: 3, ClickedLink: 2,
			SubmittedData: 1, AttachmentOpened: 1, EmailReported: 1, Error: 0,
		},
	}
	results := models.CampaignResults{
		Id:   1,
		Name: summary.Name,
		Results: []models.Result{
			{
				BaseRecipient: models.BaseRecipient{Email: "anna.mueller@example.com", FirstName: "Anna", LastName: "Müller", Position: "Finanzen"},
				Status:        "Submitted Data", Reported: false, AttachmentOpened: true, SendDate: summary.LaunchDate, ModifiedDate: summary.LaunchDate,
			},
			{
				BaseRecipient: models.BaseRecipient{Email: "bjoern@example.com", FirstName: "Björn", LastName: "Ängström", Position: "Technik"},
				Status:        "Email Reported", Reported: true, SendDate: summary.LaunchDate, ModifiedDate: summary.LaunchDate,
			},
		},
		Events: []models.Event{
			{CampaignId: 1, Email: "anna.mueller@example.com", Time: summary.LaunchDate, Message: "Clicked Link"},
		},
	}
	positions := []models.PositionStats{
		{Position: "Finanzen", Stats: models.CampaignStats{Total: 2, EmailsSent: 2, OpenedEmail: 2, ClickedLink: 1, SubmittedData: 1}},
		{Position: "Technik", Stats: models.CampaignStats{Total: 2, EmailsSent: 2, OpenedEmail: 1}},
	}
	return summary, results, positions
}

// sampleScale is a rated campaign in a trend of two.
func sampleScale() PhishScale {
	rating := models.PhishScaleResult{
		CampaignId: 1, Assessed: true, PremiseAlignment: models.PremiseAlignmentHigh,
		Notes: "Passt zur Gehaltsabrechnung im März", CueCount: 6, CueBand: models.CueBandFew,
		Difficulty: models.DifficultyVeryDifficult, DifficultyLabel: "Very difficult",
		Cues:    map[string]int{"urgency": 6},
		Catalog: []models.CueDefinition{{Key: "urgency", Category: "language_and_content", Name: "Sense of urgency"}},
	}
	launch := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)
	return PhishScale{Rating: rating, Trend: []models.PhishScaleTrendEntry{
		{CampaignId: 7, Name: "Paketbenachrichtigung mit einem sehr langen Kampagnennamen", LaunchDate: launch.AddDate(0, -3, 0),
			Stats: models.CampaignStats{EmailsSent: 10, ClickedLink: 4}, ClickRate: 40},
		{CampaignId: 1, Name: "Gehaltsabrechnung Q3 (Finanzabteilung)", LaunchDate: launch, Assessed: true,
			PremiseAlignment: models.PremiseAlignmentHigh, CueCount: 6, CueBand: models.CueBandFew,
			Difficulty: models.DifficultyVeryDifficult, DifficultyLabel: "Very difficult",
			Stats:     models.CampaignStats{EmailsSent: 4, ClickedLink: 2, SubmittedData: 1, EmailReported: 1},
			ClickRate: 50, SubmitRate: 25, ReportRate: 25},
	}}
}

// A report of a campaign that was never rated, in an organization with no
// other campaign, still renders.
func TestCampaignReportWithoutPhishScale(t *testing.T) {
	summary, results, positions := sampleData()
	if _, err := CampaignPDF(summary, results, positions, PhishScale{}); err != nil {
		t.Fatalf("CampaignPDF returned error: %v", err)
	}
	b, err := CampaignExcel(summary, results, positions, PhishScale{})
	if err != nil {
		t.Fatalf("CampaignExcel returned error: %v", err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if v, _ := f.GetCellValue("Summary", "B15"); v != "Not rated" {
		t.Errorf("Summary!B15 = %q, want Not rated", v)
	}
	for _, s := range f.GetSheetList() {
		if s == "Phish Scale" || s == "Trend" {
			t.Errorf("unexpected sheet %q", s)
		}
	}
}

func TestCampaignPDF(t *testing.T) {
	summary, results, positions := sampleData()
	b, err := CampaignPDF(summary, results, positions, sampleScale())
	if err != nil {
		t.Fatalf("CampaignPDF returned error: %v", err)
	}
	if len(b) == 0 {
		t.Fatal("CampaignPDF returned empty output")
	}
	if string(b[:5]) != "%PDF-" {
		t.Fatalf("output does not start with a PDF header: %q", b[:5])
	}
}

func TestCampaignExcel(t *testing.T) {
	summary, results, positions := sampleData()
	b, err := CampaignExcel(summary, results, positions, sampleScale())
	if err != nil {
		t.Fatalf("CampaignExcel returned error: %v", err)
	}
	if len(b) == 0 {
		t.Fatal("CampaignExcel returned empty output")
	}

	f, err := excelize.OpenReader(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("output is not a valid xlsx file: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	for _, want := range []string{"Summary", "Phish Scale", "Trend", "By Position", "Recipients", "Timeline"} {
		found := false
		for _, s := range sheets {
			if s == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected sheet %q, got sheets %v", want, sheets)
		}
	}

	name, err := f.GetCellValue("Summary", "B1")
	if err != nil {
		t.Fatalf("reading Summary!B1: %v", err)
	}
	if name != summary.Name {
		t.Errorf("Summary!B1 = %q, want %q", name, summary.Name)
	}

	for cell, want := range map[string]string{"A10": "Attachments opened", "B10": "1 (25.0%)", "A14": "NIST Phish Scale", "B15": "Very difficult", "B16": "6 - few (1-8)", "B17": "High"} {
		if v, _ := f.GetCellValue("Summary", cell); v != want {
			t.Errorf("Summary!%s = %q, want %q", cell, v, want)
		}
	}
	for cell, want := range map[string]string{"A3": summary.Name, "C2": "Not rated", "C3": "Very difficult", "G3": "50", "D3": "6"} {
		if v, _ := f.GetCellValue("Trend", cell); v != want {
			t.Errorf("Trend!%s = %q, want %q", cell, v, want)
		}
	}
	if v, _ := f.GetCellValue("Phish Scale", "C2"); v != "6" {
		t.Errorf("Phish Scale!C2 = %q, want 6", v)
	}

	email, err := f.GetCellValue("Recipients", "A2")
	if err != nil {
		t.Fatalf("reading Recipients!A2: %v", err)
	}
	if email != "anna.mueller@example.com" {
		t.Errorf("Recipients!A2 = %q, want anna.mueller@example.com", email)
	}
	for cell, want := range map[string]string{"F1": "Attachment opened", "F2": "TRUE", "F3": "FALSE"} {
		if v, _ := f.GetCellValue("Recipients", cell); v != want {
			t.Errorf("Recipients!%s = %q, want %q", cell, v, want)
		}
	}
	if v, _ := f.GetCellValue("By Position", "G1"); v != "Attachment opened" {
		t.Errorf("By Position!G1 = %q, want Attachment opened", v)
	}
}
