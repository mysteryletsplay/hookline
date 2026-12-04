package models

import (
	"sort"
	"strings"
	"time"

	log "github.com/hookline/hookline/internal/logger"
)

// Risk levels and follow-up actions used by the awareness analytics.
const (
	RiskHigh   = "high"
	RiskMedium = "medium"
	RiskLow    = "low"

	// ActionTrainNow: the person entered data, or fell for more than one
	// simulation. Train promptly and test again soon.
	ActionTrainNow = "train_now"
	// ActionRefresher: the person clicked once. A short refresher is enough.
	ActionRefresher = "refresher"
	// ActionRoutine: no failure on record. Keep them in the regular rotation.
	ActionRoutine = "routine"
)

// The follow-up intervals behind the training suggestions. They are rules of
// thumb, deliberately simple so that a customer can follow why a date was
// suggested: the worse the result, the sooner the next touchpoint.
const (
	trainNowWithin      = 14 * 24 * time.Hour
	refresherWithin     = 30 * 24 * time.Hour
	retestAfterHigh     = 30 * 24 * time.Hour
	retestAfterMedium   = 90 * 24 * time.Hour
	retestAfterLow      = 180 * 24 * time.Hour
	positionRiskHighPct = 30.0
	positionRiskMedPct  = 10.0
)

// OutcomeCounts counts delivered simulation emails by the furthest step the
// recipient took. NoReaction, Opened, Clicked and Submitted are mutually
// exclusive and add up to Delivered, which makes them suitable for a pie
// chart. Reported and AttachmentOpened are independent of them: a recipient
// can click and then report, or open the attachment and also click.
// Deleting an email without opening it leaves no trace and is part of
// NoReaction.
type OutcomeCounts struct {
	Delivered        int64 `json:"delivered"`
	NoReaction       int64 `json:"no_reaction"`
	Opened           int64 `json:"opened"`
	Clicked          int64 `json:"clicked"`
	Submitted        int64 `json:"submitted"`
	Reported         int64 `json:"reported"`
	AttachmentOpened int64 `json:"attachment_opened"`
	Errors           int64 `json:"errors"`
	// AttachmentOnly counts the emails whose recipient opened the
	// attachment but neither clicked nor submitted: a failure that the
	// exclusive buckets do not show.
	AttachmentOnly int64 `json:"attachment_only"`
}

// Failed is the number of emails whose recipient clicked the link, went on
// to submit data, or opened the attachment.
func (o OutcomeCounts) Failed() int64 { return o.Clicked + o.Submitted + o.AttachmentOnly }

func (o *OutcomeCounts) add(status string, reported, attachmentOpened bool) {
	switch status {
	case EventSent:
		o.NoReaction++
	case EventOpened:
		o.Opened++
	case EventClicked:
		o.Clicked++
	case EventDataSubmit:
		o.Submitted++
	case Error:
		o.Errors++
		return
	default:
		// Still queued or being sent: nothing was delivered yet.
		return
	}
	o.Delivered++
	if reported {
		o.Reported++
	}
	if attachmentOpened {
		o.AttachmentOpened++
		if status != EventClicked && status != EventDataSubmit {
			o.AttachmentOnly++
		}
	}
}

func pct(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}

// PositionRisk is the result of everyone sharing a Position (the
// department proxy, see PositionStats) across all campaigns.
type PositionRisk struct {
	Position    string        `json:"position"`
	People      int           `json:"people"`
	Outcomes    OutcomeCounts `json:"outcomes"`
	FailureRate float64       `json:"failure_rate"`
	ReportRate  float64       `json:"report_rate"`
	Risk        string        `json:"risk"`
}

// RecipientRisk is one person's record across all campaigns of an
// organization together with the suggested follow-up.
type RecipientRisk struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Position  string `json:"position"`
	Campaigns int    `json:"campaigns"`
	Opened    int    `json:"opened"`
	Clicked   int    `json:"clicked"`
	Submitted int    `json:"submitted"`
	Reported  int    `json:"reported"`
	// AttachmentOpened is in how many campaigns the person opened the
	// attachment.
	AttachmentOpened int        `json:"attachment_opened"`
	LastTested       time.Time  `json:"last_tested"`
	LastFailure      *time.Time `json:"last_failure"`
	Risk             string     `json:"risk"`
	Action           string     `json:"action"`
	// TrainBy is when the suggested training should have happened; nil when
	// no training is suggested.
	TrainBy *time.Time `json:"train_by"`
	// RetestOn is when the person should receive the next simulation.
	RetestOn time.Time `json:"retest_on"`
	// failures is in how many campaigns the person clicked, submitted data
	// or opened the attachment.
	failures int
}

// RiskSummary counts people per risk level.
type RiskSummary struct {
	High   int `json:"high"`
	Medium int `json:"medium"`
	Low    int `json:"low"`
}

// OrganizationAnalytics is the awareness picture of one organization across
// all its campaigns.
type OrganizationAnalytics struct {
	Campaigns int64 `json:"campaigns"`
	// AnonymizedCampaigns is how many of them had their personal data
	// removed. Their results count towards Outcomes and Positions, but
	// not towards People, Risk or Recipients: nobody can be told apart
	// in them any more.
	AnonymizedCampaigns int64           `json:"anonymized_campaigns"`
	People              int             `json:"people"`
	Outcomes            OutcomeCounts   `json:"outcomes"`
	Risk                RiskSummary     `json:"risk"`
	Positions           []PositionRisk  `json:"positions"`
	Recipients          []RecipientRisk `json:"recipients"`
	// NextRetest is the earliest suggested date for the next simulation
	// over everyone tested so far; nil when nobody was tested yet.
	NextRetest *time.Time `json:"next_retest"`
}

type analyticsRow struct {
	Email     string
	FirstName string
	LastName  string
	Position  string
	Status    string
	Reported  bool
	// AttachmentOpened is results.attachment_opened.
	AttachmentOpened bool
	SendDate         time.Time
	LaunchDate       time.Time
	// ScrubbedDate is set for a result of an anonymized campaign.
	ScrubbedDate *time.Time
}

// when is the moment a result counts for: the day its email went out, or
// the campaign launch for rows that carry no send date.
func (r analyticsRow) when() time.Time {
	if r.SendDate.IsZero() {
		return r.LaunchDate
	}
	return r.SendDate
}

// GetOrganizationAnalytics aggregates every result of every campaign of the
// organization oid into totals, a per-position breakdown and a per-person
// record with a suggested follow-up.
func GetOrganizationAnalytics(oid int64) (OrganizationAnalytics, error) {
	out := OrganizationAnalytics{Positions: []PositionRisk{}, Recipients: []RecipientRisk{}}
	if err := db.Table("campaigns").Where("organization_id = ?", oid).Count(&out.Campaigns).Error; err != nil {
		log.Error(err)
		return out, err
	}
	if err := db.Table("campaigns").Where("organization_id = ? AND scrubbed_date IS NOT NULL", oid).
		Count(&out.AnonymizedCampaigns).Error; err != nil {
		log.Error(err)
		return out, err
	}
	rows := []analyticsRow{}
	err := db.Table("results").
		Select("results.email, results.first_name, results.last_name, results.position, results.status, results.reported, results.attachment_opened, results.send_date, campaigns.launch_date, campaigns.scrubbed_date").
		Joins("JOIN campaigns ON campaigns.id = results.campaign_id").
		Where("campaigns.organization_id = ?", oid).
		Order("results.send_date asc, results.id asc").
		Scan(&rows).Error
	if err != nil {
		log.Error(err)
		return out, err
	}

	people := map[string]*RecipientRisk{}
	order := []string{}
	for _, row := range rows {
		one := OutcomeCounts{}
		one.add(row.Status, row.Reported, row.AttachmentOpened)
		out.Outcomes.add(row.Status, row.Reported, row.AttachmentOpened)
		if one.Delivered == 0 {
			continue
		}
		// An anonymized campaign only counts in the totals above and in
		// the per-position figures below.
		if row.ScrubbedDate != nil {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(row.Email))
		p, ok := people[key]
		if !ok {
			p = &RecipientRisk{Email: row.Email}
			people[key] = p
			order = append(order, key)
		}
		// Rows arrive oldest first, so the latest campaign wins for the
		// details that may change over time.
		p.FirstName, p.LastName, p.Position = row.FirstName, row.LastName, row.Position
		p.Campaigns++
		p.Opened += int(one.Opened)
		p.Clicked += int(one.Clicked)
		p.Submitted += int(one.Submitted)
		p.Reported += int(one.Reported)
		p.AttachmentOpened += int(one.AttachmentOpened)
		p.failures += int(one.Failed())
		when := row.when()
		if when.After(p.LastTested) {
			p.LastTested = when
		}
		if one.Failed() > 0 {
			t := when
			p.LastFailure = &t
		}
	}

	positions := map[string]*PositionRisk{}
	for _, key := range order {
		p := people[key]
		p.assess()
		switch p.Risk {
		case RiskHigh:
			out.Risk.High++
		case RiskMedium:
			out.Risk.Medium++
		default:
			out.Risk.Low++
		}
		if out.NextRetest == nil || p.RetestOn.Before(*out.NextRetest) {
			t := p.RetestOn
			out.NextRetest = &t
		}
		label := p.Position
		if label == "" {
			label = unspecifiedPositionLabel
		}
		pos, ok := positions[label]
		if !ok {
			pos = &PositionRisk{Position: label}
			positions[label] = pos
		}
		pos.People++
		out.Recipients = append(out.Recipients, *p)
	}
	out.People = len(out.Recipients)
	// A position's outcomes use the position each email was sent to, the
	// same snapshot the per-campaign breakdown uses.
	for _, row := range rows {
		label := row.Position
		if label == "" {
			label = unspecifiedPositionLabel
		}
		pos, ok := positions[label]
		if !ok {
			pos = &PositionRisk{Position: label}
			positions[label] = pos
		}
		pos.Outcomes.add(row.Status, row.Reported, row.AttachmentOpened)
	}
	for _, pos := range positions {
		if pos.Outcomes.Delivered == 0 {
			continue
		}
		pos.FailureRate = pct(pos.Outcomes.Failed(), pos.Outcomes.Delivered)
		pos.ReportRate = pct(pos.Outcomes.Reported, pos.Outcomes.Delivered)
		switch {
		case pos.FailureRate >= positionRiskHighPct:
			pos.Risk = RiskHigh
		case pos.FailureRate >= positionRiskMedPct:
			pos.Risk = RiskMedium
		default:
			pos.Risk = RiskLow
		}
		out.Positions = append(out.Positions, *pos)
	}
	sort.Slice(out.Positions, func(i, j int) bool {
		a, b := out.Positions[i], out.Positions[j]
		if a.FailureRate != b.FailureRate {
			return a.FailureRate > b.FailureRate
		}
		return a.Position < b.Position
	})
	riskOrder := map[string]int{RiskHigh: 0, RiskMedium: 1, RiskLow: 2}
	sort.SliceStable(out.Recipients, func(i, j int) bool {
		a, b := out.Recipients[i], out.Recipients[j]
		if riskOrder[a.Risk] != riskOrder[b.Risk] {
			return riskOrder[a.Risk] < riskOrder[b.Risk]
		}
		if fa, fb := a.failures, b.failures; fa != fb {
			return fa > fb
		}
		return strings.ToLower(a.Email) < strings.ToLower(b.Email)
	})
	return out, nil
}

// assess derives the risk level and the suggested follow-up from the
// person's record:
//
//   - high:   submitted data at least once, or failed in two or more
//     campaigns — train within 14 days of the last failure, test again 30
//     days after it.
//   - medium: failed once (clicked, or opened the attachment) — refresher
//     within 30 days, test again after 90.
//   - low:    never failed — next routine test 180 days after the last one.
func (p *RecipientRisk) assess() {
	failures := p.failures
	switch {
	case p.Submitted > 0 || failures >= 2:
		p.Risk, p.Action = RiskHigh, ActionTrainNow
		t := p.LastFailure.Add(trainNowWithin)
		p.TrainBy = &t
		p.RetestOn = p.LastFailure.Add(retestAfterHigh)
	case failures == 1:
		p.Risk, p.Action = RiskMedium, ActionRefresher
		t := p.LastFailure.Add(refresherWithin)
		p.TrainBy = &t
		p.RetestOn = p.LastFailure.Add(retestAfterMedium)
	default:
		p.Risk, p.Action = RiskLow, ActionRoutine
		p.RetestOn = p.LastTested.Add(retestAfterLow)
	}
}

// OrganizationOverview is one organization's line in the instance-wide
// overview a Super Admin sees.
type OrganizationOverview struct {
	Organization
	Users      int64         `json:"users"`
	Groups     int64         `json:"groups"`
	Campaigns  int64         `json:"campaigns"`
	People     int           `json:"people"`
	Outcomes   OutcomeCounts `json:"outcomes"`
	Risk       RiskSummary   `json:"risk"`
	NextRetest *time.Time    `json:"next_retest"`
}

// GetOrganizationsOverview returns the key figures of every organization.
// Callers must verify the requesting user holds
// PermissionManageOrganizations.
func GetOrganizationsOverview() ([]OrganizationOverview, error) {
	orgs, err := GetOrganizations()
	if err != nil {
		return nil, err
	}
	out := make([]OrganizationOverview, 0, len(orgs))
	for _, o := range orgs {
		a, err := GetOrganizationAnalytics(o.Id)
		if err != nil {
			return nil, err
		}
		line := OrganizationOverview{
			Organization: o,
			Campaigns:    a.Campaigns,
			People:       a.People,
			Outcomes:     a.Outcomes,
			Risk:         a.Risk,
			NextRetest:   a.NextRetest,
		}
		if err := db.Model(&User{}).Where("organization_id = ?", o.Id).Count(&line.Users).Error; err != nil {
			return nil, err
		}
		if err := db.Table("groups").Where("organization_id = ?", o.Id).Count(&line.Groups).Error; err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, nil
}
