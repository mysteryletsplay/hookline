package models

import (
	"sort"
	"time"

	log "github.com/hookline/hookline/internal/logger"
)

// PositionStats represents the funnel statistics for every recipient of a
// campaign who shares a given Position.
//
// Position (BaseRecipient.Position) is used as the department/group
// breakdown here rather than Group membership, because Result.Position is
// a snapshot of each recipient's position taken when the campaign was
// created (see PostCampaign), while a Group's membership is live and can
// drift after the campaign has already run. The same tradeoff is already
// documented for the CEO Fraud library template, which uses Position as a
// department proxy for the same reason — GoPhish has no separate
// Department field.
type PositionStats struct {
	Position string        `json:"position"`
	Stats    CampaignStats `json:"stats"`
}

// unspecifiedPositionLabel is shown for recipients whose Position was left
// blank, so the reporting UI has something readable to group them under.
const unspecifiedPositionLabel = "(unspecified)"

// GetCampaignStatsByPosition returns the funnel stats for a campaign,
// broken down by each recipient's Position. It verifies the campaign is
// belongs to the organization oid before returning any data.
func GetCampaignStatsByPosition(id int64, oid int64) ([]PositionStats, error) {
	if _, err := GetCampaignSummary(id, oid); err != nil {
		return nil, err
	}
	positions := []string{}
	err := db.Table("results").Where("campaign_id = ?", id).Group("position").Pluck("position", &positions).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}
	out := make([]PositionStats, 0, len(positions))
	for _, p := range positions {
		label := p
		if label == "" {
			label = unspecifiedPositionLabel
		}
		stats, err := getCampaignStatsWhere(id, "position = ?", p)
		if err != nil {
			log.Error(err)
			return nil, err
		}
		out = append(out, PositionStats{Position: label, Stats: stats})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out, nil
}

// RecipientHistoryEntry is one campaign's result for a single recipient,
// used to show that recipient's history across every campaign the current
// user has run against them.
type RecipientHistoryEntry struct {
	CampaignId   int64  `json:"campaign_id"`
	CampaignName string `json:"campaign_name"`
	Status       string `json:"status"`
	Reported     bool   `json:"reported"`
	// AttachmentOpened is set when the recipient opened an attachment of
	// the email (see Result.AttachmentOpened).
	AttachmentOpened bool      `json:"attachment_opened"`
	SendDate         time.Time `json:"send_date"`
	ModifiedDate     time.Time `json:"modified_date"`
}

// GetRecipientHistory returns every result recorded for the given email
// address across all campaigns of the organization oid, most recent first. This powers
// the per-recipient drill-down in the reporting UI (e.g. "has this person
// fallen for a simulated phish before?").
func GetRecipientHistory(email string, oid int64) ([]RecipientHistoryEntry, error) {
	entries := []RecipientHistoryEntry{}
	err := db.Table("results").
		Select("results.campaign_id as campaign_id, campaigns.name as campaign_name, results.status, results.reported, results.attachment_opened, results.send_date, results.modified_date").
		Joins("JOIN campaigns ON campaigns.id = results.campaign_id").
		Where("campaigns.organization_id = ? AND results.email = ?", oid, email).
		Order("results.send_date desc").
		Scan(&entries).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}
	return entries, nil
}
