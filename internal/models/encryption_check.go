package models

import (
	"fmt"

	"github.com/hookline/hookline/internal/crypto"
)

// checkEncryptionConfig verifies, once at startup, that the configured
// HOOKLINE_ENCRYPTION_KEY can actually read what is in the database.
//
// It fails when the key is malformed, when the database holds encrypted
// values but no key is set, and when the key is not the one the data was
// encrypted with. Any of these would otherwise only surface later, as
// campaigns that cannot be loaded and captured events that are not stored.
func checkEncryptionConfig() error {
	if err := crypto.Validate(); err != nil {
		return err
	}
	samples := []struct {
		what  string
		table string
		col   string
	}{
		{"SMTP credentials", "smtp", "password"},
		{"SMTP credentials", "smtp", "username"},
		{"IMAP credentials", "imap", "password"},
		{"IMAP credentials", "imap", "username"},
		{"captured event data", "events", "details"},
	}
	for _, s := range samples {
		var values []string
		err := db.Table(s.table).Where(s.col+" LIKE ?", crypto.Prefix+"%").Limit(1).Pluck(s.col, &values).Error
		if err != nil {
			return err
		}
		if len(values) == 0 {
			continue
		}
		if !crypto.Enabled() {
			return fmt.Errorf("the database contains encrypted %s but %s is not set", s.what, crypto.KeyEnvVar)
		}
		if _, err := crypto.Decrypt(values[0]); err != nil {
			return fmt.Errorf("%s does not match the key the stored %s were encrypted with: %v", crypto.KeyEnvVar, s.what, err)
		}
	}
	return nil
}
