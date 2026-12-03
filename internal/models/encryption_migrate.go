package models

import (
	"errors"

	"github.com/hookline/hookline/internal/crypto"
	log "github.com/hookline/hookline/internal/logger"
)

// ErrEncryptionKeyNotConfigured is returned by MigrateEncryption when
// HOOKLINE_ENCRYPTION_KEY isn't set — there would be nothing to encrypt
// values with.
var ErrEncryptionKeyNotConfigured = errors.New("HOOKLINE_ENCRYPTION_KEY is not configured")

// EncryptionMigrationReport summarizes what MigrateEncryption did (or, in
// dry-run mode, would do).
type EncryptionMigrationReport struct {
	SMTPEncrypted   int
	SMTPSkipped     int
	IMAPEncrypted   int
	IMAPSkipped     int
	EventsEncrypted int
	EventsSkipped   int
}

// MigrateEncryption backfills encryption onto SMTP/IMAP credentials and
// Event.Details rows that were written before HOOKLINE_ENCRYPTION_KEY was
// set, so an existing install can turn encryption on without losing access
// to data written while it was off. Rows that are already encrypted (or
// empty) are left alone, so this is safe to run more than once.
//
// With dryRun true, nothing is written — the returned report describes what
// would change.
func MigrateEncryption(dryRun bool) (EncryptionMigrationReport, error) {
	report := EncryptionMigrationReport{}
	if !crypto.Enabled() {
		return report, ErrEncryptionKeyNotConfigured
	}

	// SMTP rows are decrypted by an AfterFind hook, so scanning into []SMTP
	// would hide whether a row is already encrypted. Read the raw columns.
	type rawSMTP struct {
		Id       int64
		Username string
		Password string
	}
	smtps := []rawSMTP{}
	if err := db.Table("smtp").Select("id, username, password").Find(&smtps).Error; err != nil {
		log.Error(err)
		return report, err
	}
	for _, s := range smtps {
		needsUsername := s.Username != "" && !crypto.IsEncrypted(s.Username)
		needsPassword := s.Password != "" && !crypto.IsEncrypted(s.Password)
		if !needsUsername && !needsPassword {
			report.SMTPSkipped++
			continue
		}
		report.SMTPEncrypted++
		if dryRun {
			continue
		}
		encUsername, err := crypto.Encrypt(s.Username)
		if err != nil {
			return report, err
		}
		encPassword, err := crypto.Encrypt(s.Password)
		if err != nil {
			return report, err
		}
		err = db.Model(&SMTP{}).Where("id = ?", s.Id).
			UpdateColumns(map[string]interface{}{"username": encUsername, "password": encPassword}).Error
		if err != nil {
			log.Error(err)
			return report, err
		}
	}

	imaps := []IMAP{}
	if err := db.Find(&imaps).Error; err != nil {
		log.Error(err)
		return report, err
	}
	for _, im := range imaps {
		needsUsername := im.Username != "" && !crypto.IsEncrypted(im.Username)
		needsPassword := im.Password != "" && !crypto.IsEncrypted(im.Password)
		if !needsUsername && !needsPassword {
			report.IMAPSkipped++
			continue
		}
		report.IMAPEncrypted++
		if dryRun {
			continue
		}
		encUsername, err := crypto.Encrypt(im.Username)
		if err != nil {
			return report, err
		}
		encPassword, err := crypto.Encrypt(im.Password)
		if err != nil {
			return report, err
		}
		err = db.Model(&IMAP{}).Where("user_id = ?", im.UserId).
			UpdateColumns(map[string]interface{}{"username": encUsername, "password": encPassword}).Error
		if err != nil {
			log.Error(err)
			return report, err
		}
	}

	// Events have a BeforeSave/AfterFind hook that transparently
	// encrypts/decrypts Details, so ORM-scanning into []Event here would
	// mask whether a row was already encrypted. Read the raw column instead.
	type rawEvent struct {
		Id      int64
		Details string
	}
	rawEvents := []rawEvent{}
	if err := db.Table("events").Select("id, details").Find(&rawEvents).Error; err != nil {
		log.Error(err)
		return report, err
	}
	for _, e := range rawEvents {
		if e.Details == "" || crypto.IsEncrypted(e.Details) {
			report.EventsSkipped++
			continue
		}
		report.EventsEncrypted++
		if dryRun {
			continue
		}
		enc, err := crypto.Encrypt(e.Details)
		if err != nil {
			return report, err
		}
		// UpdateColumn (not Update) skips the BeforeSave hook, which would
		// otherwise try to encrypt the already-encrypted value we just made.
		err = db.Model(&Event{}).Where("id = ?", e.Id).UpdateColumn("details", enc).Error
		if err != nil {
			log.Error(err)
			return report, err
		}
	}

	return report, nil
}
