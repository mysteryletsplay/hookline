package controllers

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"

	"github.com/hookline/hookline/internal/models"
)

// openAttachment requests the attachment tracking picture under path and
// checks that the transparent pixel comes back.
func openAttachment(t *testing.T, ctx *testContext, path, rid string) {
	t.Helper()
	url := ctx.phishServer.URL + path
	if rid != "" {
		url = fmt.Sprintf("%s?%s=%s", url, models.RecipientParameter, rid)
	}
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("error requesting %s: %v", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status for %s: %d", url, resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("the tracking picture may be cached: Cache-Control %q", cc)
	}
	got, _ := io.ReadAll(resp.Body)
	expected, err := os.ReadFile("internal/webui/static/images/pixel.png")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, expected) {
		t.Fatalf("unexpected picture from %s", url)
	}
}

func TestAttachmentOpenedRecordsEventAndFlag(t *testing.T) {
	ctx := setupTest(t)
	defer tearDown(t, ctx)
	result := getFirstCampaign(t).Results[0]

	openAttachment(t, ctx, models.AttachmentTrackingPath, result.RId)

	campaign := getFirstCampaign(t)
	result = campaign.Results[0]
	if !result.AttachmentOpened {
		t.Fatal("attachment_opened was not set")
	}
	// Whoever opened the attachment opened the email.
	if result.Status != models.EventOpened {
		t.Fatalf("expected status %s, got %s", models.EventOpened, result.Status)
	}
	last := campaign.Events[len(campaign.Events)-1]
	if last.Message != models.EventAttachmentOpened {
		t.Fatalf("expected event %s, got %s", models.EventAttachmentOpened, last.Message)
	}
	stats, err := models.GetCampaignSummary(campaign.Id, 1)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Stats.AttachmentOpened != 1 || stats.Stats.OpenedEmail != 1 {
		t.Fatalf("unexpected stats: %+v", stats.Stats)
	}
}

// A click stays the furthest step when the attachment is opened later.
func TestAttachmentOpenedKeepsClick(t *testing.T) {
	ctx := setupTest(t)
	defer tearDown(t, ctx)
	result := getFirstCampaign(t).Results[0]
	clickLink(t, ctx, result.RId, getFirstCampaign(t).Page.HTML)
	openAttachment(t, ctx, "/landing"+models.AttachmentTrackingPath, result.RId)

	result = getFirstCampaign(t).Results[0]
	if result.Status != models.EventClicked || !result.AttachmentOpened {
		t.Fatalf("expected a click with the attachment opened, got %s / %v", result.Status, result.AttachmentOpened)
	}
}

// Without a recipient id the picture is answered, so it can be inserted as
// a linked picture in Office, and nothing is recorded.
func TestAttachmentPictureWithoutRecipient(t *testing.T) {
	ctx := setupTest(t)
	defer tearDown(t, ctx)
	before := len(getFirstCampaign(t).Events)
	openAttachment(t, ctx, models.AttachmentTrackingPath, "")
	if after := len(getFirstCampaign(t).Events); after != before {
		t.Fatalf("a request without recipient recorded %d events", after-before)
	}
}

func TestAttachmentUnknownRecipientIs404(t *testing.T) {
	ctx := setupTest(t)
	defer tearDown(t, ctx)
	resp, err := http.Get(fmt.Sprintf("%s%s?%s=bogus", ctx.phishServer.URL, models.AttachmentTrackingPath, models.RecipientParameter))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for an unknown recipient, got %d", resp.StatusCode)
	}
}

// A test email records nothing.
func TestAttachmentPreviewRecordsNothing(t *testing.T) {
	ctx := setupTest(t)
	defer tearDown(t, ctx)
	req := getFirstEmailRequest(t)
	before := len(getFirstCampaign(t).Events)
	openAttachment(t, ctx, models.AttachmentTrackingPath, req.RId)
	if after := len(getFirstCampaign(t).Events); after != before {
		t.Fatal("a test email recorded an event")
	}
}

func TestAttachmentTransparencyRequest(t *testing.T) {
	ctx := setupTest(t)
	defer tearDown(t, ctx)
	result := getFirstCampaign(t).Results[0]
	transparencyRequest(t, ctx, result, result.RId+TransparencySuffix, models.AttachmentTrackingPath)
	if getFirstCampaign(t).Results[0].AttachmentOpened {
		t.Fatal("a transparency request counted as an open")
	}
}
