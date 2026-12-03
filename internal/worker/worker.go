package worker

import (
	"context"
	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/safe"
	"time"

	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/mailer"
	"github.com/hookline/hookline/internal/models"
	"github.com/sirupsen/logrus"
)

// Worker is an interface that defines the operations needed for a background worker
type Worker interface {
	Start()
	LaunchCampaign(c models.Campaign)
	SendTestEmail(s *models.EmailRequest) error
}

// DefaultWorker is the background worker that handles watching for new campaigns and sending emails appropriately.
type DefaultWorker struct {
	mailer mailer.Mailer
}

// New creates a new worker object to handle the creation of campaigns
func New(options ...func(Worker) error) (Worker, error) {
	defaultMailer := mailer.NewMailWorker()
	w := &DefaultWorker{
		mailer: defaultMailer,
	}
	for _, opt := range options {
		if err := opt(w); err != nil {
			return nil, err
		}
	}
	return w, nil
}

// WithMailer sets the mailer for a given worker.
// By default, workers use a standard, default mailworker.
func WithMailer(m mailer.Mailer) func(*DefaultWorker) error {
	return func(w *DefaultWorker) error {
		w.mailer = m
		return nil
	}
}

// processCampaigns loads maillogs scheduled to be sent before the provided
// time and sends them to the mailer.
func (w *DefaultWorker) processCampaigns(t time.Time) error {
	ms, err := models.GetQueuedMailLogs(t.UTC())
	if err != nil {
		log.Error(err)
		return err
	}
	// Lock the MailLogs (they will be unlocked after processing)
	err = models.LockMailLogs(ms, true)
	if err != nil {
		return err
	}
	campaignCache := make(map[int64]models.Campaign)
	// We'll group the maillogs by campaign ID to (roughly) group
	// them by sending profile. This lets the mailer re-use the Sender
	// instead of having to re-connect to the SMTP server for every
	// email.
	msg := make(map[int64][]mailer.Mail)
	for _, m := range ms {
		// We cache the campaign here to greatly reduce the time it takes to
		// generate the message (ref #1726)
		c, ok := campaignCache[m.CampaignId]
		if !ok {
			c, err = models.GetCampaignMailContext(m.CampaignId)
			if err != nil {
				return err
			}
			campaignCache[c.Id] = c
		}
		if err := m.CacheCampaign(&c); err != nil {
			return err
		}
		msg[m.CampaignId] = append(msg[m.CampaignId], m)
	}

	// Next, we process each group of maillogs in parallel
	for cid, msc := range msg {
		safe.Go("campaign mail queueing", func() {
			c := campaignCache[cid]
			if c.Status == models.CampaignQueued {
				err := c.UpdateStatus(models.CampaignInProgress)
				if err != nil {
					log.Error(err)
					return
				}
			}
			log.WithFields(logrus.Fields{
				"num_emails": len(msc),
			}).Info("Sending emails to mailer for processing")
			w.mailer.Queue(msc)
		})
	}
	return nil
}

// Start launches the worker to poll the database every minute for any pending maillogs
// that need to be processed.
func (w *DefaultWorker) Start() {
	log.Info("Background Worker Started Successfully - Waiting for Campaigns")
	go w.mailer.Start(context.Background())
	for t := range time.Tick(1 * time.Minute) {
		var err error
		// A panic while processing one tick must not stop the polling loop.
		safe.Do("campaign processing", func() { err = w.processCampaigns(t) })
		if err != nil {
			log.Error(err)
		}
		safe.Do("campaign auto-completion", func() { w.autoCompleteCampaigns(t) })
	}
}

// autoCompleteCampaigns completes the campaigns whose waiting period (see
// models.GetCampaignsToAutoComplete) has passed. Ported from Gophish-NG.
func (w *DefaultWorker) autoCompleteCampaigns(t time.Time) {
	cs, err := models.GetCampaignsToAutoComplete(t.UTC())
	if err != nil {
		log.Error(err)
		return
	}
	for _, c := range cs {
		log.WithFields(logrus.Fields{
			"campaign_id": c.Id,
		}).Info("Completing campaign automatically")
		// Completed inside the campaign's own organization.
		if err := models.CompleteCampaign(c.Id, c.OrganizationId); err != nil {
			log.Error(err)
			continue
		}
		details := map[string]any{"automatic": true, "after_days": c.AutoCompleteAfterDays}
		target := &audit.Target{Type: "campaign", ID: c.Id, Name: c.Name}
		audit.Record(audit.Event{Event: audit.EventCampaignCompleted, Outcome: audit.OutcomeSuccess,
			OrganizationID: c.OrganizationId, Target: target, Details: details})
		if c.ScrubOnComplete {
			audit.Record(audit.Event{Event: audit.EventCampaignScrubbed, Outcome: audit.OutcomeSuccess,
				OrganizationID: c.OrganizationId, Target: target, Details: details})
		}
	}
}

// LaunchCampaign starts a campaign
func (w *DefaultWorker) LaunchCampaign(c models.Campaign) {
	ms, err := models.GetMailLogsByCampaign(c.Id)
	if err != nil {
		log.Error(err)
		return
	}
	if err := models.LockMailLogs(ms, true); err != nil {
		log.Error(err)
		return
	}
	// This is required since you cannot pass a slice of values
	// that implements an interface as a slice of that interface.
	mailEntries := []mailer.Mail{}
	currentTime := time.Now().UTC()
	campaignMailCtx, err := models.GetCampaignMailContext(c.Id)
	if err != nil {
		log.Error(err)
		return
	}
	for _, m := range ms {
		// Only send the emails scheduled to be sent for the past minute to
		// respect the campaign scheduling options
		if m.SendDate.After(currentTime) {
			if err := m.Unlock(); err != nil {
				log.Error(err)
			}
			continue
		}
		err = m.CacheCampaign(&campaignMailCtx)
		if err != nil {
			log.Error(err)
			return
		}
		mailEntries = append(mailEntries, m)
	}
	// Every mail can be scheduled for later (a spread-out campaign, or a
	// database that rounds the send date up to the next second). Those are
	// picked up by the periodic check in Start.
	if len(mailEntries) == 0 {
		return
	}
	w.mailer.Queue(mailEntries)
}

// SendTestEmail sends a test email
func (w *DefaultWorker) SendTestEmail(s *models.EmailRequest) error {
	go func() {
		ms := []mailer.Mail{s}
		w.mailer.Queue(ms)
	}()
	return <-s.ErrorChan
}
