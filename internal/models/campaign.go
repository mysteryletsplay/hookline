package models

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/hookline/hookline/internal/crypto"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/webhook"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// Campaign is a struct representing a created campaign
type Campaign struct {
	Id             int64     `json:"id"`
	UserId         int64     `json:"-"`
	OrganizationId int64     `json:"-" gorm:"column:organization_id"`
	Name           string    `json:"name" gorm:"not null"`
	CreatedDate    time.Time `json:"created_date"`
	LaunchDate     time.Time `json:"launch_date"`
	SendByDate     time.Time `json:"send_by_date"`
	CompletedDate  time.Time `json:"completed_date"`
	TemplateId     int64     `json:"-"`
	Template       Template  `json:"template" gorm:"-"`
	PageId         int64     `json:"-"`
	Page           Page      `json:"page" gorm:"-"`
	Status         string    `json:"status"`
	Results        []Result  `json:"results,omitempty" gorm:"-"`
	Groups         []Group   `json:"groups,omitempty" gorm:"-"`
	Events         []Event   `json:"timeline,omitempty" gorm:"-"`
	SMTPId         int64     `json:"-"`
	// Template, Page, SMTP, Results, Groups and Events are loaded and
	// saved by explicit queries; gorm ignores them. A campaign only
	// references its template, page and sending profile and never writes
	// through to them.
	SMTP SMTP   `json:"smtp" gorm:"-"`
	URL  string `json:"url"`
	// ScrubOnComplete marks an anonymous campaign: when it is completed,
	// the personal data of its results and events is removed and only the
	// figures stay (see ScrubCampaign).
	ScrubOnComplete bool `json:"scrub_on_complete"`
	// ScrubbedDate is when that happened; nil while the campaign still
	// holds personal data.
	ScrubbedDate *time.Time `json:"scrubbed_date"`
	// AutoCompleteAfterDays, when > 0, lets the worker complete the
	// campaign that many days after its send-by date (or its launch date
	// when it has none). 0 means it is only completed by hand.
	AutoCompleteAfterDays int `json:"auto_complete_after_days"`
	// Tags are the names of the organization's tags on this object. nil in
	// a request leaves them as they are.
	Tags []string `json:"tags" gorm:"-"`
}

// Anonymized reports whether the personal data of the campaign was removed.
func (c *Campaign) Anonymized() bool { return c.ScrubbedDate != nil }

// CampaignResults is a struct representing the results from a campaign
type CampaignResults struct {
	Id     int64  `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	// ScrubbedDate is set once the campaign was anonymized.
	ScrubbedDate *time.Time `json:"scrubbed_date"`
	Results      []Result   `json:"results,omitempty" gorm:"-"`
	Events       []Event    `json:"timeline,omitempty" gorm:"-"`
}

// CampaignSummaries is a struct representing the overview of campaigns
type CampaignSummaries struct {
	Total     int64             `json:"total"`
	Campaigns []CampaignSummary `json:"campaigns" gorm:"-"`
}

// CampaignSummary is a struct representing the overview of a single camaign
type CampaignSummary struct {
	Id            int64     `json:"id"`
	CreatedDate   time.Time `json:"created_date"`
	LaunchDate    time.Time `json:"launch_date"`
	SendByDate    time.Time `json:"send_by_date"`
	CompletedDate time.Time `json:"completed_date"`
	Status        string    `json:"status"`
	Name          string    `json:"name"`
	// ScrubOnComplete, ScrubbedDate and AutoCompleteAfterDays mirror the
	// campaign's fields so that lists can show them.
	ScrubOnComplete       bool          `json:"scrub_on_complete"`
	ScrubbedDate          *time.Time    `json:"scrubbed_date"`
	AutoCompleteAfterDays int           `json:"auto_complete_after_days"`
	Stats                 CampaignStats `json:"stats" gorm:"-"`
	Tags                  []string      `json:"tags" gorm:"-"`
}

// CampaignStats is a struct representing the statistics for a single campaign
type CampaignStats struct {
	Total         int64 `json:"total"`
	EmailsSent    int64 `json:"sent"`
	OpenedEmail   int64 `json:"opened"`
	ClickedLink   int64 `json:"clicked"`
	SubmittedData int64 `json:"submitted_data"`
	EmailReported int64 `json:"email_reported"`
	// AttachmentOpened counts recipients who loaded the tracking picture
	// of an attachment. Like EmailReported it is not part of the funnel.
	AttachmentOpened int64 `json:"attachment_opened"`
	Error            int64 `json:"error"`
}

// Event contains the fields for an event
// that occurs during the campaign
type Event struct {
	Id         int64     `json:"-"`
	CampaignId int64     `json:"campaign_id"`
	Email      string    `json:"email"`
	Time       time.Time `json:"time"`
	Message    string    `json:"message"`
	Details    string    `json:"details"`
}

// EventDetails is a struct that wraps common attributes we want to store
// in an event
type EventDetails struct {
	Payload url.Values        `json:"payload"`
	Browser map[string]string `json:"browser"`
}

// BeforeSave encrypts Details (which can hold credentials a target typed
// into a cloned login page) before it's written to the database. It's a
// GORM v1 callback, invoked automatically on every Save/Create.
func (e *Event) BeforeSave(tx *gorm.DB) error {
	enc, err := crypto.Encrypt(e.Details)
	if err != nil {
		return err
	}
	e.Details = enc
	return nil
}

// AfterSave restores the plaintext Details on the in-memory struct once the
// row is written, so callers that keep using the Event after saving it never
// see ciphertext.
func (e *Event) AfterSave(tx *gorm.DB) error {
	dec, err := crypto.Decrypt(e.Details)
	if err != nil {
		return err
	}
	e.Details = dec
	return nil
}

// AfterFind decrypts Details after it's loaded from the database, however
// it was loaded — a plain query, a Preload, or a Related() association —
// so every read path sees plaintext transparently. It's a no-op for rows
// written before encryption was enabled.
func (e *Event) AfterFind(tx *gorm.DB) error {
	dec, err := crypto.Decrypt(e.Details)
	if err != nil {
		return err
	}
	e.Details = dec
	return nil
}

// EventError is a struct that wraps an error that occurs when sending an
// email to a recipient
type EventError struct {
	Error string `json:"error"`
}

// ErrCampaignNameNotSpecified indicates there was no template given by the user
var ErrCampaignNameNotSpecified = errors.New("Campaign name not specified")

// ErrGroupNotSpecified indicates there was no template given by the user
var ErrGroupNotSpecified = errors.New("No groups specified")

// ErrTemplateNotSpecified indicates there was no template given by the user
var ErrTemplateNotSpecified = errors.New("No email template specified")

// ErrPageNotSpecified indicates a landing page was not provided for the campaign
var ErrPageNotSpecified = errors.New("No landing page specified")

// ErrSMTPNotSpecified indicates a sending profile was not provided for the campaign
var ErrSMTPNotSpecified = errors.New("No sending profile specified")

// ErrTemplateNotFound indicates the template specified does not exist in the database
var ErrTemplateNotFound = errors.New("Template not found")

// ErrGroupNotFound indicates a group specified by the user does not exist in the database
var ErrGroupNotFound = errors.New("Group not found")

// ErrPageNotFound indicates a page specified by the user does not exist in the database
var ErrPageNotFound = errors.New("Page not found")

// ErrSMTPNotFound indicates a sending profile specified by the user does not exist in the database
var ErrSMTPNotFound = errors.New("Sending profile not found")

// ErrInvalidSendByDate indicates that the user specified a send by date that occurs before the
// launch date
var ErrInvalidSendByDate = errors.New("The launch date must be before the \"send emails by\" date")

// RecipientParameter is the URL parameter that points to the result ID for a recipient.
const RecipientParameter = "rid"

// AttachmentTrackingPath is where the phishing server answers the tracking
// picture of attachments, below the campaign URL's path like /track. Any
// address in an attachment that ends with it is replaced by the
// recipient's own when the email is sent.
const AttachmentTrackingPath = "/track/attachment"

// Validate checks to make sure there are no invalid fields in a submitted campaign
func (c *Campaign) Validate() error {
	if err := validateTagNames(normalizeTagNames(c.Tags)); err != nil {
		return err
	}
	switch {
	case c.Name == "":
		return ErrCampaignNameNotSpecified
	case len(c.Groups) == 0:
		return ErrGroupNotSpecified
	case c.Template.Name == "":
		return ErrTemplateNotSpecified
	case c.Page.Name == "":
		return ErrPageNotSpecified
	case c.SMTP.Name == "":
		return ErrSMTPNotSpecified
	case !c.SendByDate.IsZero() && !c.LaunchDate.IsZero() && c.SendByDate.Before(c.LaunchDate):
		return ErrInvalidSendByDate
	}
	return nil
}

// UpdateStatus changes the campaign status appropriately
func (c *Campaign) UpdateStatus(s string) error {
	// This could be made simpler, but I think there's a bug in gorm
	return db.Table("campaigns").Where("id=?", c.Id).Update("status", s).Error
}

// AddEvent creates a new campaign event in the database
func AddEvent(e *Event, campaignID int64) error {
	e.CampaignId = campaignID
	e.Time = time.Now().UTC()

	whs, err := GetActiveWebhooks()
	if err == nil {
		whEndPoints := []webhook.EndPoint{}
		for _, wh := range whs {
			whEndPoints = append(whEndPoints, webhook.EndPoint{
				URL:    wh.URL,
				Secret: wh.Secret,
			})
		}
		// Webhooks are sent from goroutines, while the Save below encrypts
		// e.Details in place. Hand them their own copy.
		payload := *e
		webhook.SendAll(whEndPoints, &payload)
	} else {
		log.Errorf("error getting active webhooks: %v", err)
	}

	return db.Save(e).Error
}

// getDetails retrieves the related attributes of the campaign
// from the database. If the Events and the Results are not available,
// an error is returned. Otherwise, the attribute name is set to [Deleted],
// indicating the user deleted the attribute (template, smtp, etc.)
func (c *Campaign) getDetails() error {
	err := db.Where("campaign_id=?", c.Id).Find(&c.Results).Error
	if err != nil {
		log.Warnf("%s: results not found for campaign", err)
		return err
	}
	err = db.Where("campaign_id=?", c.Id).Find(&c.Events).Error
	if err != nil {
		log.Warnf("%s: events not found for campaign", err)
		return err
	}
	// gorm adds the primary key of a filled-in destination to the query, so
	// each nested object is cleared before it is loaded by its own id.
	c.Template = Template{}
	err = db.Table("templates").Where("id=?", c.TemplateId).First(&c.Template).Error
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return err
		}
		c.Template = Template{Name: "[Deleted]"}
		log.Warnf("%s: template not found for campaign", err)
	}
	err = db.Where("template_id=?", c.Template.Id).Find(&c.Template.Attachments).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		log.Warn(err)
		return err
	}
	c.Page = Page{}
	err = db.Table("pages").Where("id=?", c.PageId).First(&c.Page).Error
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return err
		}
		c.Page = Page{Name: "[Deleted]"}
		log.Warnf("%s: page not found for campaign", err)
	}
	c.SMTP = SMTP{}
	err = db.Table("smtp").Where("id=?", c.SMTPId).First(&c.SMTP).Error
	if err != nil {
		// Check if the SMTP was deleted
		if err != gorm.ErrRecordNotFound {
			return err
		}
		c.SMTP = SMTP{Name: "[Deleted]"}
		log.Warnf("%s: sending profile not found for campaign", err)
	}
	err = db.Where("smtp_id=?", c.SMTP.Id).Find(&c.SMTP.Headers).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		log.Warn(err)
		return err
	}
	return nil
}

// getBaseURL returns the Campaign's configured URL.
// This is used to implement the TemplateContext interface.
func (c *Campaign) getBaseURL() string {
	return c.URL
}

// getFromAddress returns the Campaign's configured SMTP "From" address.
// This is used to implement the TemplateContext interface.
func (c *Campaign) getFromAddress() string {
	return c.SMTP.FromAddress
}

// generateSendDate creates a sendDate
func (c *Campaign) generateSendDate(idx int, totalRecipients int) time.Time {
	// If no send date is specified, just return the launch date
	if c.SendByDate.IsZero() || c.SendByDate.Equal(c.LaunchDate) {
		return c.LaunchDate
	}
	// Otherwise, we can calculate the range of minutes to send emails
	// (since we only poll once per minute)
	totalMinutes := c.SendByDate.Sub(c.LaunchDate).Minutes()

	// Next, we can determine how many minutes should elapse between emails
	minutesPerEmail := totalMinutes / float64(totalRecipients)

	// Then, we can calculate the offset for this particular email
	offset := int(minutesPerEmail * float64(idx))

	// Finally, we can just add this offset to the launch date to determine
	// when the email should be sent
	return c.LaunchDate.Add(time.Duration(offset) * time.Minute)
}

// getCampaignStats returns a CampaignStats object for the campaign with the given campaign ID.
// It also backfills numbers as appropriate with a running total, so that the values are aggregated.
func getCampaignStats(cid int64) (CampaignStats, error) {
	return getCampaignStatsWhere(cid, "")
}

// getCampaignStatsWhere is the shared implementation behind getCampaignStats
// and the per-position breakdown used for department/group reporting
// (GetCampaignStatsByPosition). extraWhere, when non-empty, further
// restricts which of the campaign's results are counted (e.g. "position = ?"),
// while the funnel-cascade logic (a submission implies a click, a click
// implies an open, etc.) stays identical either way.
func getCampaignStatsWhere(cid int64, extraWhere string, args ...interface{}) (CampaignStats, error) {
	s := CampaignStats{}
	query := db.Table("results").Where("campaign_id = ?", cid)
	if extraWhere != "" {
		query = query.Where(extraWhere, args...)
	}
	// Each count below adds its own condition. Without a new session gorm
	// would keep adding them to the same statement, and every count after
	// the first would be filtered by all the conditions before it.
	query = query.Session(&gorm.Session{})
	err := query.Count(&s.Total).Error
	if err != nil {
		return s, err
	}
	query.Where("status=?", EventDataSubmit).Count(&s.SubmittedData)
	if err != nil {
		return s, err
	}
	query.Where("status=?", EventClicked).Count(&s.ClickedLink)
	if err != nil {
		return s, err
	}
	query.Where("reported=?", true).Count(&s.EmailReported)
	if err != nil {
		return s, err
	}
	err = query.Where("attachment_opened=?", true).Count(&s.AttachmentOpened).Error
	if err != nil {
		return s, err
	}
	// Every submitted data event implies they clicked the link
	s.ClickedLink += s.SubmittedData
	err = query.Where("status=?", EventOpened).Count(&s.OpenedEmail).Error
	if err != nil {
		return s, err
	}
	// Every clicked link event implies they opened the email
	s.OpenedEmail += s.ClickedLink
	err = query.Where("status=?", EventSent).Count(&s.EmailsSent).Error
	if err != nil {
		return s, err
	}
	// Every opened email event implies the email was sent
	s.EmailsSent += s.OpenedEmail
	err = query.Where("status=?", Error).Count(&s.Error).Error
	return s, err
}

// GetCampaigns returns every campaign that belongs to the given
// organization.
func GetCampaigns(oid int64) ([]Campaign, error) {
	cs := []Campaign{}
	err := db.Where("organization_id = ?", oid).Find(&cs).Error
	if err != nil {
		log.Error(err)
		return cs, err
	}
	for i := range cs {
		err = cs[i].getDetails()
		if err != nil {
			log.Error(err)
		}
	}
	tags, _ := tagsByObject(TaggableCampaign, oid)
	for i := range cs {
		cs[i].Tags = tagsOrEmpty(tags, cs[i].Id)
	}
	return cs, err
}

// GetCampaignSummaries gets the summary objects for all the campaigns of
// the given organization.
func GetCampaignSummaries(oid int64) (CampaignSummaries, error) {
	overview := CampaignSummaries{}
	cs := []CampaignSummary{}
	// Get the basic campaign information
	query := db.Table("campaigns").Where("organization_id = ?", oid)
	query = query.Select(campaignSummaryColumns)
	err := query.Scan(&cs).Error
	if err != nil {
		log.Error(err)
		return overview, err
	}
	for i := range cs {
		s, err := getCampaignStats(cs[i].Id)
		if err != nil {
			log.Error(err)
			return overview, err
		}
		cs[i].Stats = s
	}
	tags, _ := tagsByObject(TaggableCampaign, oid)
	for i := range cs {
		cs[i].Tags = tagsOrEmpty(tags, cs[i].Id)
	}
	overview.Total = int64(len(cs))
	overview.Campaigns = cs
	return overview, nil
}

const campaignSummaryColumns = "id, name, created_date, launch_date, send_by_date, completed_date, status, " +
	"scrub_on_complete, scrubbed_date, auto_complete_after_days"

// GetCampaignSummary gets the summary object for a campaign specified by the campaign ID
func GetCampaignSummary(id int64, oid int64) (CampaignSummary, error) {
	cs := CampaignSummary{}
	query := db.Table("campaigns").Where("organization_id = ? AND id = ?", oid, id)
	query = query.Select(campaignSummaryColumns)
	// Take, not Scan: Scan reports no error when there is no such row,
	// and a campaign of another organization must come back as not found.
	err := query.Take(&cs).Error
	if err != nil {
		log.Error(err)
		return cs, err
	}
	s, err := getCampaignStats(cs.Id)
	if err != nil {
		log.Error(err)
		return cs, err
	}
	cs.Stats = s
	loadTags(&cs.Tags, TaggableCampaign, cs.Id, oid)
	return cs, nil
}

// GetCampaignMailContext returns a campaign object with just the relevant
// data needed to generate and send emails. This includes the top-level
// metadata, the template, and the sending profile.
//
// This should only ever be used if you specifically want this lightweight
// context, since it returns a non-standard campaign object.
// ref: #1726
//
// It is not scoped to an organization: it serves the mail worker, which
// works from campaign ids it read from its own queue, never from a request.
func GetCampaignMailContext(id int64) (Campaign, error) {
	c := Campaign{}
	err := db.Where("id = ?", id).First(&c).Error
	if err != nil {
		return c, err
	}
	c.SMTP = SMTP{}
	err = db.Table("smtp").Where("id=?", c.SMTPId).First(&c.SMTP).Error
	if err != nil {
		return c, err
	}
	err = db.Where("smtp_id=?", c.SMTP.Id).Find(&c.SMTP.Headers).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return c, err
	}
	c.Template = Template{}
	err = db.Table("templates").Where("id=?", c.TemplateId).First(&c.Template).Error
	if err != nil {
		return c, err
	}
	err = db.Where("template_id=?", c.Template.Id).Find(&c.Template.Attachments).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return c, err
	}
	return c, nil
}

// GetCampaignByID returns the campaign with the given id regardless of
// which organization owns it. It serves the phishing server and the mail
// worker, which resolve a campaign from a result or queue entry they have
// already looked up; API handlers must use GetCampaign.
func GetCampaignByID(id int64) (Campaign, error) {
	c := Campaign{}
	err := db.Where("id = ?", id).First(&c).Error
	if err != nil {
		log.Errorf("%s: campaign not found", err)
		return c, err
	}
	err = c.getDetails()
	return c, err
}

// GetCampaign returns the campaign, if it exists, specified by the given id and organization id.
func GetCampaign(id int64, oid int64) (Campaign, error) {
	c := Campaign{}
	err := db.Where("id = ?", id).Where("organization_id = ?", oid).First(&c).Error
	if err != nil {
		log.Errorf("%s: campaign not found", err)
		return c, err
	}
	err = c.getDetails()
	loadTags(&c.Tags, TaggableCampaign, c.Id, oid)
	return c, err
}

// GetCampaignResults returns just the campaign results for the given campaign
func GetCampaignResults(id int64, oid int64) (CampaignResults, error) {
	cr := CampaignResults{}
	err := db.Table("campaigns").Where("id=? and organization_id=?", id, oid).First(&cr).Error
	if err != nil {
		log.WithFields(logrus.Fields{
			"campaign_id": id,
			"error":       err,
		}).Error(err)
		return cr, err
	}
	err = db.Table("results").Where("campaign_id=?", cr.Id).Find(&cr.Results).Error
	if err != nil {
		log.Errorf("%s: results not found for campaign", err)
		return cr, err
	}
	err = db.Table("events").Where("campaign_id=?", cr.Id).Find(&cr.Events).Error
	if err != nil {
		log.Errorf("%s: events not found for campaign", err)
		return cr, err
	}
	return cr, err
}

// GetQueuedCampaigns returns the campaigns that are queued up for this given minute
func GetQueuedCampaigns(t time.Time) ([]Campaign, error) {
	cs := []Campaign{}
	err := db.Where("launch_date <= ?", t).
		Where("status = ?", CampaignQueued).Find(&cs).Error
	if err != nil {
		log.Error(err)
	}
	log.Infof("Found %d Campaigns to run\n", len(cs))
	for i := range cs {
		err = cs[i].getDetails()
		if err != nil {
			log.Error(err)
		}
	}
	return cs, err
}

// PostCampaign inserts a campaign and all associated records into the database.
func PostCampaign(c *Campaign, uid int64) error {
	err := c.Validate()
	if err != nil {
		return err
	}
	// Fill in the details
	c.UserId = uid
	if err = resolveOrganization(&c.OrganizationId, uid); err != nil {
		return err
	}
	oid := c.OrganizationId
	c.CreatedDate = time.Now().UTC()
	c.CompletedDate = time.Time{}
	// A new campaign is never anonymized yet, whatever the request says.
	c.ScrubbedDate = nil
	if c.AutoCompleteAfterDays < 0 {
		c.AutoCompleteAfterDays = 0
	}
	c.Status = CampaignQueued
	if c.LaunchDate.IsZero() {
		c.LaunchDate = c.CreatedDate
	} else {
		c.LaunchDate = c.LaunchDate.UTC()
	}
	if !c.SendByDate.IsZero() {
		c.SendByDate = c.SendByDate.UTC()
	}
	if c.LaunchDate.Before(c.CreatedDate) || c.LaunchDate.Equal(c.CreatedDate) {
		c.Status = CampaignInProgress
	}
	// Check to make sure all the groups already exist
	// Also, later we'll need to know the total number of recipients (counting
	// duplicates is ok for now), so we'll do that here to save a loop.
	totalRecipients := 0
	for i, g := range c.Groups {
		c.Groups[i], err = GetGroupByName(g.Name, oid)
		if err == gorm.ErrRecordNotFound {
			log.WithFields(logrus.Fields{
				"group": g.Name,
			}).Error("Group does not exist")
			return ErrGroupNotFound
		} else if err != nil {
			log.Error(err)
			return err
		}
		totalRecipients += len(c.Groups[i].Targets)
	}
	// Check to make sure the template exists
	t, err := GetTemplateByName(c.Template.Name, oid)
	if err == gorm.ErrRecordNotFound {
		log.WithFields(logrus.Fields{
			"template": c.Template.Name,
		}).Error("Template does not exist")
		return ErrTemplateNotFound
	} else if err != nil {
		log.Error(err)
		return err
	}
	c.Template = t
	c.TemplateId = t.Id
	// Check to make sure the page exists
	p, err := GetPageByName(c.Page.Name, oid)
	if err == gorm.ErrRecordNotFound {
		log.WithFields(logrus.Fields{
			"page": c.Page.Name,
		}).Error("Page does not exist")
		return ErrPageNotFound
	} else if err != nil {
		log.Error(err)
		return err
	}
	c.Page = p
	c.PageId = p.Id
	// Check to make sure the sending profile exists
	s, err := GetSMTPByName(c.SMTP.Name, oid)
	if err == gorm.ErrRecordNotFound {
		log.WithFields(logrus.Fields{
			"smtp": c.SMTP.Name,
		}).Error("Sending profile does not exist")
		return ErrSMTPNotFound
	} else if err != nil {
		log.Error(err)
		return err
	}
	c.SMTP = s
	c.SMTPId = s.Id
	// Insert into the DB
	err = db.Save(c).Error
	if err != nil {
		log.Error(err)
		return err
	}
	err = AddEvent(&Event{Message: "Campaign Created"}, c.Id)
	if err != nil {
		log.Error(err)
	}
	// Insert all the results
	resultMap := make(map[string]bool)
	recipientIndex := 0
	tx := db.Begin()
	for _, g := range c.Groups {
		// Insert a result for each target in the group
		for _, t := range g.Targets {
			// Remove duplicate results - we should only
			// send emails to unique email addresses.
			if _, ok := resultMap[t.Email]; ok {
				continue
			}
			resultMap[t.Email] = true
			sendDate := c.generateSendDate(recipientIndex, totalRecipients)
			r := &Result{
				BaseRecipient: BaseRecipient{
					Email:     t.Email,
					Position:  t.Position,
					FirstName: t.FirstName,
					LastName:  t.LastName,
				},
				Status:       StatusScheduled,
				CampaignId:   c.Id,
				UserId:       c.UserId,
				SendDate:     sendDate,
				Reported:     false,
				ModifiedDate: c.CreatedDate,
			}
			err = r.GenerateId(tx)
			if err != nil {
				log.Error(err)
				tx.Rollback()
				return err
			}
			processing := false
			if r.SendDate.Before(c.CreatedDate) || r.SendDate.Equal(c.CreatedDate) {
				r.Status = StatusSending
				processing = true
			}
			err = tx.Save(r).Error
			if err != nil {
				log.WithFields(logrus.Fields{
					"email": t.Email,
				}).Errorf("error creating result: %v", err)
				tx.Rollback()
				return err
			}
			c.Results = append(c.Results, *r)
			log.WithFields(logrus.Fields{
				"email":     r.Email,
				"send_date": sendDate,
			}).Debug("creating maillog")
			m := &MailLog{
				UserId:     c.UserId,
				CampaignId: c.Id,
				RId:        r.RId,
				SendDate:   sendDate,
				Processing: processing,
			}
			err = tx.Save(m).Error
			if err != nil {
				log.WithFields(logrus.Fields{
					"email": t.Email,
				}).Errorf("error creating maillog entry: %v", err)
				tx.Rollback()
				return err
			}
			recipientIndex++
		}
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	// The campaign exists and may already be sending: a failure to store
	// its tags must not report it as not created.
	if err := saveTags(&c.Tags, TaggableCampaign, c.Id, c.OrganizationId); err != nil {
		log.Error(err)
	}
	return nil
}

// DeleteCampaign deletes the specified campaign
func DeleteCampaign(id int64) error {
	log.WithFields(logrus.Fields{
		"campaign_id": id,
	}).Info("Deleting campaign")
	// Delete all the campaign results
	err := db.Where("campaign_id=?", id).Delete(&Result{}).Error
	if err != nil {
		log.Error(err)
		return err
	}
	err = db.Where("campaign_id=?", id).Delete(&Event{}).Error
	if err != nil {
		log.Error(err)
		return err
	}
	err = db.Where("campaign_id=?", id).Delete(&MailLog{}).Error
	if err != nil {
		log.Error(err)
		return err
	}
	if err = deleteTagsFor(TaggableCampaign, id); err != nil {
		return err
	}
	if err = deletePhishScaleFor(id); err != nil {
		log.Error(err)
		return err
	}
	// Delete the campaign
	err = db.Delete(&Campaign{Id: id}).Error
	if err != nil {
		log.Error(err)
	}
	return err
}

// CompleteCampaign effectively "ends" a campaign.
// Any future emails clicked will return a simple "404" page.
func CompleteCampaign(id int64, oid int64) error {
	log.WithFields(logrus.Fields{
		"campaign_id": id,
	}).Info("Marking campaign as complete")
	c, err := GetCampaign(id, oid)
	if err != nil {
		return err
	}
	// Delete any maillogs still set to be sent out, preventing future emails
	err = db.Where("campaign_id=?", id).Delete(&MailLog{}).Error
	if err != nil {
		log.Error(err)
		return err
	}
	// Don't overwrite original completed time
	if c.Status == CampaignComplete {
		return nil
	}
	// Mark the campaign as complete
	c.CompletedDate = time.Now().UTC()
	c.Status = CampaignComplete
	err = db.Model(&Campaign{}).Where("id=? and organization_id=?", id, oid).
		Select([]string{"completed_date", "status"}).UpdateColumns(&c).Error
	if err != nil {
		log.Error(err)
		return err
	}
	// An anonymous campaign loses its personal data now that it is over.
	if c.ScrubOnComplete {
		if err := ScrubCampaign(id, oid); err != nil {
			log.Error(err)
			return err
		}
	}
	return nil
}

// GetCampaignsToAutoComplete returns the campaigns of every organization
// that opted into automatic completion, are not complete yet and whose
// waiting period has passed at t. The period starts at the send-by date,
// or at the launch date when there is none, so that opens, clicks and
// reports that arrive after the last email still count. Ported from
// Gophish-NG.
//
// It is not scoped to an organization: it serves the worker, which
// completes each campaign inside the campaign's own organization.
func GetCampaignsToAutoComplete(t time.Time) ([]Campaign, error) {
	cs := []Campaign{}
	// The deadline is computed in Go: date arithmetic differs between
	// SQLite and MySQL.
	err := db.Where("status <> ?", CampaignComplete).
		Where("auto_complete_after_days > 0").Find(&cs).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}
	due := make([]Campaign, 0, len(cs))
	for _, c := range cs {
		ref := c.SendByDate
		if ref.IsZero() {
			ref = c.LaunchDate
		}
		if ref.IsZero() {
			continue
		}
		if t.After(ref.AddDate(0, 0, c.AutoCompleteAfterDays)) {
			due = append(due, c)
		}
	}
	return due, nil
}

// ErrCampaignNotComplete is returned when a campaign that is still running
// is to be anonymized.
var ErrCampaignNotComplete = errors.New("Only a completed campaign can be anonymized")

// anonymizedName is what the name column of an anonymized result shows.
const anonymizedName = "Anonymized"

// anonymizedEmail is the pseudonym that replaces a recipient's address. It
// is derived from the result's RId, a random token that says nothing about
// the person, so every recipient keeps a timeline of their own.
func anonymizedEmail(rid string) string {
	if rid == "" {
		return "anonymized"
	}
	return "anonymized-" + rid
}

// ScrubCampaign permanently removes the personal data of a completed
// campaign of the organization oid: names, email addresses, IP addresses,
// locations, submitted form data and browser details. What stays is what
// the statistics need: each result's status, dates, reported flag and
// position (the department), under a pseudonym. It cannot be undone and is
// safe to call twice. Ported from Gophish-NG, which also blanks the
// position; HookLine keeps it for the per-department figures.
func ScrubCampaign(id int64, oid int64) error {
	c := Campaign{}
	err := db.Where("id = ? AND organization_id = ?", id, oid).First(&c).Error
	if err != nil {
		log.Errorf("%s: campaign not found", err)
		return err
	}
	if c.Anonymized() {
		return nil
	}
	if c.Status != CampaignComplete {
		return ErrCampaignNotComplete
	}
	results := []Result{}
	if err := db.Where("campaign_id = ?", id).Find(&results).Error; err != nil {
		log.Error(err)
		return err
	}
	pseudonyms := make(map[string]string, len(results))
	for _, r := range results {
		pseudonyms[r.Email] = anonymizedEmail(r.RId)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, r := range results {
			err := tx.Model(&Result{}).Where("id = ?", r.Id).
				Updates(map[string]interface{}{
					"email":      pseudonyms[r.Email],
					"first_name": anonymizedName,
					"last_name":  "",
					"ip":         "",
					"latitude":   0,
					"longitude":  0,
				}).Error
			if err != nil {
				return err
			}
		}
		events := []Event{}
		if err := tx.Where("campaign_id = ?", id).Find(&events).Error; err != nil {
			return err
		}
		for i := range events {
			e := &events[i]
			if e.Email != "" {
				if p, ok := pseudonyms[e.Email]; ok {
					e.Email = p
				} else {
					// No result for this address: still not left behind.
					e.Email = anonymizedEmail("")
				}
			}
			e.Details = scrubEventDetails(e.Details, pseudonyms)
			// Save, not Updates: the hooks encrypt the details again.
			if err := tx.Save(e).Error; err != nil {
				return err
			}
		}
		// Emails that were never sent would still carry the address.
		if err := tx.Where("campaign_id = ?", id).Delete(&MailLog{}).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		return tx.Model(&Campaign{}).Where("id = ?", id).Update("scrubbed_date", now).Error
	})
}

// scrubEventDetails removes what identifies a person from the details of
// an event: the submitted form data, the browser (address and user agent)
// and any recipient address quoted in an error message.
func scrubEventDetails(details string, pseudonyms map[string]string) string {
	if details == "" {
		return details
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(details), &m); err != nil {
		// Not a JSON object, so nothing that is known to be harmless.
		return ""
	}
	delete(m, "payload")
	delete(m, "browser")
	if msg, ok := m["error"].(string); ok {
		for email, pseudonym := range pseudonyms {
			if email != "" {
				msg = strings.ReplaceAll(msg, email, pseudonym)
			}
		}
		m["error"] = msg
	}
	out, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(out)
}
