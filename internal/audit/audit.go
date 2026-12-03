// Package audit writes an append-only trail of security-relevant
// actions: who signed in, who changed which account, who launched, exported
// or deleted a campaign, and which organization a Super Admin worked in.
//
// Each event is one JSON object on its own line (JSON Lines), so the file
// can be shipped to a SIEM or read with jq. Because every value is a JSON
// string, an attacker-chosen username cannot forge additional entries.
//
// Ported from Gophish-NG. HookLine adds the organization to every entry and
// the events for organizations, exports and security keys.
package audit

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	log "github.com/hookline/hookline/internal/logger"
)

// Config controls where the audit log is written.
type Config struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
}

// Event names. They are stable: queries and dashboards rely on them.
const (
	EventLoginSuccess    = "login_success"
	EventLoginFailure    = "login_failure"
	EventPasswordChanged = "password_changed"
	EventAPIKeyReset     = "api_key_reset"
	EventLogout          = "logout"

	// Security keys (FIDO2/WebAuthn). Registered, renamed and deleted are
	// what a user does with their own keys; reset is an administrator or
	// the command line removing all keys of a user.
	EventWebAuthnRegistered = "webauthn_credential_registered"
	EventWebAuthnRenamed    = "webauthn_credential_renamed"
	EventWebAuthnDeleted    = "webauthn_credential_deleted"
	EventWebAuthnReset      = "webauthn_reset"
	// EventWebAuthnCloneDetected: a key answered with a signature counter
	// that was already used, and the login was refused.
	EventWebAuthnCloneDetected = "webauthn_clone_detected"
	// EventOrganizationSecurityChanged: the login policy of an
	// organization (require_fido2, api_keys_disabled) was changed.
	EventOrganizationSecurityChanged = "organization_security_changed"

	EventUserCreated  = "user_created"
	EventUserModified = "user_modified"
	EventUserDeleted  = "user_deleted"

	EventOrganizationCreated  = "organization_created"
	EventOrganizationModified = "organization_modified"
	EventOrganizationDeleted  = "organization_deleted"
	// EventOrganizationSwitched is written when a Super Admin starts
	// working in an organization other than the one of the previous
	// request (see X-Organization-Id).
	EventOrganizationSwitched = "organization_switched"

	EventCampaignCreated   = "campaign_created"
	EventCampaignLaunched  = "campaign_launched"
	EventCampaignCompleted = "campaign_completed"
	EventCampaignDeleted   = "campaign_deleted"
	EventCampaignExported  = "campaign_exported"
	// EventCampaignScrubbed: the personal data of a campaign was removed.
	EventCampaignScrubbed = "campaign_scrubbed"

	// Content packs: templates and pages leaving or entering an
	// organization as a file.
	EventContentPackExported = "content_pack_exported"
	EventContentPackImported = "content_pack_imported"
)

// Outcome values.
const (
	OutcomeSuccess = "success"
	OutcomeFailure = "failure"
)

// Reasons for a failed login.
const (
	ReasonUnknownUser     = "unknown_user"
	ReasonInvalidPassword = "invalid_password"
	ReasonAccountLocked   = "account_locked"
	ReasonPasswordChange  = "password_change_required"
	ReasonRateLimited     = "rate_limited"
	// The second login step.
	ReasonWebAuthnChallenge   = "webauthn_challenge_invalid"
	ReasonWebAuthnFailed      = "webauthn_failed"
	ReasonWebAuthnClone       = "webauthn_clone_detected"
	ReasonWebAuthnUnavailable = "webauthn_not_configured"
)

// Actor is who performed the action. ID is omitted when unknown, as for a
// login attempt with a username that does not exist.
type Actor struct {
	ID       int64  `json:"id,omitempty"`
	Username string `json:"username,omitempty"`
	Role     string `json:"role,omitempty"`
}

// Target is the object the action was performed on.
type Target struct {
	Type string `json:"type,omitempty"`
	ID   int64  `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Event is a single audit record.
type Event struct {
	Time    time.Time `json:"time"`
	Event   string    `json:"event"`
	Outcome string    `json:"outcome"`
	// OrganizationID is the organization the action took place in: the one
	// the actor worked in, which for a Super Admin can differ from their
	// own. Zero (omitted) for instance-wide events without one.
	OrganizationID int64          `json:"organization_id,omitempty"`
	Actor          *Actor         `json:"actor,omitempty"`
	Target         *Target        `json:"target,omitempty"`
	SourceIP       string         `json:"source_ip,omitempty"`
	Reason         string         `json:"reason,omitempty"`
	Details        map[string]any `json:"details,omitempty"`
}

var (
	mu     sync.Mutex
	sink   io.Writer
	closer io.Closer
)

// Setup opens the audit log named by the config. With a nil or disabled
// config nothing is written. Calling it again closes the previous file.
func Setup(c *Config) error {
	mu.Lock()
	defer mu.Unlock()
	_ = closeLocked()
	if c == nil || !c.Enabled {
		return nil
	}
	if c.Path == "" {
		return fmt.Errorf("audit log is enabled but audit_log.path is empty")
	}
	// 0600: the file holds usernames and client addresses.
	f, err := os.OpenFile(c.Path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		return fmt.Errorf("cannot open the audit log: %w", err)
	}
	// An existing file keeps the mode it had; tighten it.
	if err = f.Chmod(0600); err != nil {
		_ = f.Close()
		return fmt.Errorf("cannot restrict the audit log to its owner: %w", err)
	}
	sink, closer = f, f
	return nil
}

// SetWriter sends the events to w instead of a file; nil turns the log off.
// It returns a function that restores the previous destination. For tests.
func SetWriter(w io.Writer) (restore func()) {
	mu.Lock()
	defer mu.Unlock()
	prevSink, prevCloser := sink, closer
	sink, closer = w, nil
	return func() {
		mu.Lock()
		defer mu.Unlock()
		sink, closer = prevSink, prevCloser
	}
}

// Close closes the audit log.
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	return closeLocked()
}

func closeLocked() error {
	var err error
	if closer != nil {
		err = closer.Close()
	}
	sink, closer = nil, nil
	return err
}

// Enabled reports whether events are being written.
func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return sink != nil
}

// Record writes one event. A failure to write is logged and never stops the
// action that is being recorded.
func Record(e Event) {
	mu.Lock()
	defer mu.Unlock()
	if sink == nil {
		return
	}
	if e.Time.IsZero() {
		e.Time = time.Now().UTC()
	}
	line, err := json.Marshal(e)
	if err != nil {
		log.Errorf("audit: cannot encode event %q: %v", e.Event, err)
		return
	}
	if _, err = sink.Write(append(line, '\n')); err != nil {
		log.Errorf("audit: cannot write event %q: %v", e.Event, err)
	}
}

// SourceIP returns the client address of a request without the port.
func SourceIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
