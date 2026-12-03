// Package fido2 adds FIDO2/WebAuthn security keys as a second login step.
//
// It wraps github.com/go-webauthn/webauthn with HookLine's policy (who
// needs a key), its storage (models.WebAuthnCredential) and a server-side
// store for the challenges of running ceremonies.
//
// The relying party is configured once at startup with Setup. Without a
// configuration no key can be registered or used, and a login that needs
// one is refused rather than let through.
package fido2

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/models"
)

// ErrNotConfigured is returned when a ceremony is started without a
// webauthn section in the configuration.
var ErrNotConfigured = errors.New("Sign-in with security keys is not configured on this server")

// ErrCloneDetected is returned by FinishLogin when the signature counter
// of the key did not move forward: a second copy of the key may exist.
var ErrCloneDetected = errors.New("The security key reported a signature counter that was already used")

var (
	mu                    sync.RWMutex
	relyingParty          *webauthn.WebAuthn
	requiredForSuperAdmin *bool
)

// Setup configures the relying party. A nil configuration, or one without
// an rp_id, turns security keys off.
func Setup(conf *config.WebAuthn) error {
	mu.Lock()
	defer mu.Unlock()
	relyingParty, requiredForSuperAdmin = nil, nil
	if conf == nil {
		return nil
	}
	requiredForSuperAdmin = conf.RequiredForSuperAdmin
	rpID := strings.TrimSpace(conf.RPID)
	if rpID == "" {
		if len(conf.RPOrigins) > 0 {
			return errors.New("webauthn: rp_origins is set but rp_id is missing")
		}
		return nil
	}
	origins := conf.RPOrigins
	if len(origins) == 0 {
		origins = []string{"https://" + rpID}
	}
	name := conf.RPDisplayName
	if name == "" {
		name = "HookLine"
	}
	w, err := webauthn.New(&webauthn.Config{
		RPID:                  rpID,
		RPDisplayName:         name,
		RPOrigins:             origins,
		AttestationPreference: protocol.PreferNoAttestation,
		// Password managers and some platforms answer with extension
		// outputs nobody asked for. They are not used, so they are not a
		// reason to fail a login.
		ExtensionsUnsolicitedOutputPolicy: protocol.UnsolicitedOutputPolicyIgnore,
	})
	if err != nil {
		return fmt.Errorf("webauthn: %w", err)
	}
	relyingParty = w
	return nil
}

func party() *webauthn.WebAuthn {
	mu.RLock()
	defer mu.RUnlock()
	return relyingParty
}

// Enabled reports whether security keys can be registered and used.
func Enabled() bool {
	return party() != nil
}

// RPID returns the configured relying party id, or "".
func RPID() string {
	if p := party(); p != nil {
		return p.Config.RPID
	}
	return ""
}

// Required reports whether the policy demands a security key of the user,
// who has registered the given number of keys.
//
// The organization decides for its users (require_fido2). For a Super
// Admin the instance decides as well (webauthn.required_for_super_admin):
// unset, a key is required from the moment one is registered, so the last
// one cannot be removed again; true, one must be registered at the next
// login; false, the instance asks for nothing.
//
// Independently of this, a user who has a key always signs in with it.
func Required(u models.User, registered int) bool {
	if u.Organization.RequireFIDO2 {
		return true
	}
	if u.Role.Slug != models.RoleSuperAdmin {
		return false
	}
	mu.RLock()
	required := requiredForSuperAdmin
	mu.RUnlock()
	if required == nil {
		return registered > 0
	}
	return *required
}

// user adapts a HookLine user and their keys to the library.
type user struct {
	models.User
	credentials []webauthn.Credential
}

// userHandle is the id the authenticator stores for the account. It
// carries no personal data.
func userHandle(id int64) []byte {
	return []byte(fmt.Sprintf("hookline-user-%d", id))
}

func (u user) WebAuthnID() []byte                         { return userHandle(u.Id) }
func (u user) WebAuthnName() string                       { return u.Username }
func (u user) WebAuthnDisplayName() string                { return u.Username }
func (u user) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

func adapt(u models.User, stored []models.WebAuthnCredential) user {
	out := user{User: u}
	for _, c := range stored {
		id, err := base64.RawURLEncoding.DecodeString(c.CredentialID)
		if err != nil {
			continue
		}
		cred := webauthn.Credential{
			ID:              id,
			PublicKey:       c.PublicKey,
			AttestationType: c.AttestationType,
			Flags: webauthn.CredentialFlags{
				UserPresent:    true,
				UserVerified:   c.UserVerified,
				BackupEligible: c.BackupEligible,
				BackupState:    c.BackupState,
			},
			Authenticator: webauthn.Authenticator{SignCount: uint32(c.SignCount)},
		}
		for _, t := range strings.Split(c.Transports, ",") {
			if t != "" {
				cred.Transport = append(cred.Transport, protocol.AuthenticatorTransport(t))
			}
		}
		out.credentials = append(out.credentials, cred)
	}
	return out
}

// BeginRegistration returns the options the browser passes to
// navigator.credentials.create and the state to keep until the answer.
func BeginRegistration(u models.User, stored []models.WebAuthnCredential) (*protocol.CredentialCreation, *webauthn.SessionData, error) {
	p := party()
	if p == nil {
		return nil, nil, ErrNotConfigured
	}
	wu := adapt(u, stored)
	return p.BeginRegistration(wu,
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementDiscouraged,
			UserVerification: protocol.VerificationPreferred,
		}),
		// The same authenticator is not registered twice.
		webauthn.WithExclusions(webauthn.Credentials(wu.credentials).CredentialDescriptors()),
	)
}

// FinishRegistration verifies the browser's answer and returns the new
// key, not yet stored.
func FinishRegistration(u models.User, stored []models.WebAuthnCredential, session webauthn.SessionData, response []byte) (models.WebAuthnCredential, error) {
	p := party()
	if p == nil {
		return models.WebAuthnCredential{}, ErrNotConfigured
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return models.WebAuthnCredential{}, err
	}
	cred, err := p.CreateCredential(adapt(u, stored), session, parsed)
	if err != nil {
		return models.WebAuthnCredential{}, err
	}
	transports := make([]string, 0, len(cred.Transport))
	for _, t := range cred.Transport {
		transports = append(transports, string(t))
	}
	aaguid := ""
	if id, err := uuid.FromBytes(cred.Authenticator.AAGUID); err == nil && id != uuid.Nil {
		aaguid = id.String()
	}
	return models.WebAuthnCredential{
		UserId:          u.Id,
		CredentialID:    base64.RawURLEncoding.EncodeToString(cred.ID),
		PublicKey:       cred.PublicKey,
		SignCount:       int64(cred.Authenticator.SignCount),
		AAGUID:          aaguid,
		Transports:      strings.Join(transports, ","),
		AttestationType: cred.AttestationType,
		BackupEligible:  cred.Flags.BackupEligible,
		BackupState:     cred.Flags.BackupState,
		UserVerified:    cred.Flags.UserVerified,
	}, nil
}

// BeginLogin returns the options the browser passes to
// navigator.credentials.get and the state to keep until the answer.
func BeginLogin(u models.User, stored []models.WebAuthnCredential) (*protocol.CredentialAssertion, *webauthn.SessionData, error) {
	p := party()
	if p == nil {
		return nil, nil, ErrNotConfigured
	}
	return p.BeginLogin(adapt(u, stored), webauthn.WithUserVerification(protocol.VerificationPreferred))
}

// FinishLogin verifies the browser's answer against the user's keys and
// returns the key that signed, with its counter and flags brought up to
// date but not yet stored. With ErrCloneDetected the key is returned too,
// so the caller can say which one it was.
func FinishLogin(u models.User, stored []models.WebAuthnCredential, session webauthn.SessionData, response []byte) (models.WebAuthnCredential, error) {
	p := party()
	if p == nil {
		return models.WebAuthnCredential{}, ErrNotConfigured
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return models.WebAuthnCredential{}, err
	}
	cred, err := p.ValidateLogin(adapt(u, stored), session, parsed)
	if err != nil {
		return models.WebAuthnCredential{}, err
	}
	id := base64.RawURLEncoding.EncodeToString(cred.ID)
	for _, c := range stored {
		if c.CredentialID != id {
			continue
		}
		if cred.Authenticator.CloneWarning {
			return c, ErrCloneDetected
		}
		c.SignCount = int64(cred.Authenticator.SignCount)
		c.BackupState = cred.Flags.BackupState
		c.UserVerified = c.UserVerified || cred.Flags.UserVerified
		return c, nil
	}
	return models.WebAuthnCredential{}, errors.New("The security key is not registered for this account")
}

// Detail returns the developer message of a library error, for the server
// log. The message for the user stays generic.
func Detail(err error) string {
	var perr *protocol.Error
	if errors.As(err, &perr) {
		return strings.TrimSpace(perr.Details + " " + perr.DevInfo)
	}
	return err.Error()
}
