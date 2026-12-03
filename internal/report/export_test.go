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
			SubmittedData: 1, EmailReported: 1, Error: 0,
		},
	}
	results := models.CampaignResults{
		Id:   1,
		Name: summary.Name,
		Results: []models.Result{
			{
				BaseRecipient: models.BaseRecipient{Email: "anna.mueller@example.com", FirstName: "Anna", LastName: "Müller", Position: "Finanzen"},
				Status:        "Submitted Data", Reported: false, SendDate: summary.LaunchDate, ModifiedDate: summary.LaunchDate,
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

func TestCampaignPDF(t *testing.T) {
	summary, results, positions := sampleData()
	b, err := CampaignPDF(summary, results, positions)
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
	b, err := CampaignExcel(summary, results, positions)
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
	for _, want := range []string{"Summary", "By Position", "Recipients", "Timeline"} {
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

	email, err := f.GetCellValue("Recipients", "A2")
	if err != nil {
		t.Fatalf("reading Recipients!A2: %v", err)
	}
	if email != "anna.mueller@example.com" {
		t.Errorf("Recipients!A2 = %q, want anna.mueller@example.com", email)
	}
}
