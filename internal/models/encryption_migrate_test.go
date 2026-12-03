package models

import (
	"net/url"
	"strings"

	"github.com/hookline/hookline/internal/crypto"

	check "gopkg.in/check.v1"
)

func (s *ModelsSuite) TestMigrateEncryptionRequiresKey(ch *check.C) {
	_, err := MigrateEncryption(true)
	ch.Assert(err, check.Equals, ErrEncryptionKeyNotConfigured)
}

func (s *ModelsSuite) TestMigrateEncryptionBackfillsPlaintextRows(ch *check.C) {
	// Write SMTP, IMAP and Event rows while no key is configured, so they
	// land in the database as plaintext - simulating an existing install.
	smtp := SMTP{
		Name:        "Migrate SMTP",
		Host:        "1.1.1.1:25",
		FromAddress: "foo@example.com",
		UserId:      1,
		Username:    "smtp-user",
		Password:    "smtp-plain-password",
	}
	ch.Assert(PostSMTP(&smtp), check.Equals, nil)

	im := IMAP{
		UserId:   1,
		Enabled:  true,
		Host:     "localhost",
		Port:     993,
		Username: "imap-user",
		Password: "imap-plain-password",
	}
	ch.Assert(PostIMAP(&im, 1), check.Equals, nil)

	campaign := s.createCampaign(ch)
	ch.Assert(len(campaign.Results), check.Not(check.Equals), 0)
	result := campaign.Results[0]
	err := result.HandleFormSubmit(EventDetails{
		Payload: url.Values{"password": []string{"event-plain-password"}},
	})
	ch.Assert(err, check.Equals, nil)

	// Now turn encryption on and run the migration in dry-run mode first:
	// it must report what it would do without changing anything on disk.
	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()

	dryReport, err := MigrateEncryption(true)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(dryReport.SMTPEncrypted >= 1, check.Equals, true)
	ch.Assert(dryReport.IMAPEncrypted >= 1, check.Equals, true)
	ch.Assert(dryReport.EventsEncrypted >= 1, check.Equals, true)

	var rawPassword string
	row := db.Table("smtp").Where("id = ?", smtp.Id).Select("password").Row()
	ch.Assert(row.Scan(&rawPassword), check.Equals, nil)
	ch.Assert(rawPassword, check.Equals, "smtp-plain-password") // untouched by dry run

	// Now run it for real.
	report, err := MigrateEncryption(false)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(report.SMTPEncrypted >= 1, check.Equals, true)
	ch.Assert(report.IMAPEncrypted >= 1, check.Equals, true)
	ch.Assert(report.EventsEncrypted >= 1, check.Equals, true)

	row = db.Table("smtp").Where("id = ?", smtp.Id).Select("password").Row()
	ch.Assert(row.Scan(&rawPassword), check.Equals, nil)
	ch.Assert(strings.HasPrefix(rawPassword, crypto.Prefix), check.Equals, true)

	var rawIMAPPassword string
	row = db.Table("imap").Where("user_id = ?", int64(1)).Select("password").Row()
	ch.Assert(row.Scan(&rawIMAPPassword), check.Equals, nil)
	ch.Assert(strings.HasPrefix(rawIMAPPassword, crypto.Prefix), check.Equals, true)

	var rawEventDetails string
	row = db.Table("events").
		Where("campaign_id = ? and message = ?", campaign.Id, EventDataSubmit).
		Select("details").Row()
	ch.Assert(row.Scan(&rawEventDetails), check.Equals, nil)
	ch.Assert(strings.HasPrefix(rawEventDetails, crypto.Prefix), check.Equals, true)
	ch.Assert(strings.Contains(rawEventDetails, "event-plain-password"), check.Equals, false)

	// Everything must still read back correctly through the model layer.
	gotSMTP, err := GetSMTP(smtp.Id, 1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(gotSMTP.Password, check.Equals, "smtp-plain-password")

	gotIMAP, err := GetIMAP(1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(gotIMAP), check.Equals, 1)
	ch.Assert(gotIMAP[0].Password, check.Equals, "imap-plain-password")

	gotCampaign, err := GetCampaign(campaign.Id, campaign.UserId)
	ch.Assert(err, check.Equals, nil)
	found := false
	for _, e := range gotCampaign.Events {
		if e.Message == EventDataSubmit {
			found = true
			ch.Assert(strings.Contains(e.Details, "event-plain-password"), check.Equals, true)
		}
	}
	ch.Assert(found, check.Equals, true)

	// Running it again must be a no-op (everything already encrypted).
	report2, err := MigrateEncryption(false)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(report2.SMTPEncrypted, check.Equals, 0)
	ch.Assert(report2.IMAPEncrypted, check.Equals, 0)
	ch.Assert(report2.EventsEncrypted, check.Equals, 0)
}
