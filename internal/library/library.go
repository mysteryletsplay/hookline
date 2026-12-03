// Package library provides HookLine's built-in attack template library: a
// set of ready-made, editable Template/Page pairs covering common phishing
// pretexts, along with the operator-facing guidance (OSINT tips, pretext
// notes) and target-facing awareness content (red flags, follow-up email)
// for each one.
//
// Entries here are read-only reference content compiled into the binary.
// "Importing" an entry (see Import) copies it into real Template/Page rows
// owned by the calling user, which they can then edit freely like any
// other template — the library itself never changes.
package library

// Template describes one entry in the attack template library.
type Template struct {
	// Key uniquely identifies this entry (used in the API path and for
	// Import). Stable across releases — don't repurpose an existing key.
	Key string `json:"key"`

	Category    string `json:"category"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Difficulty is a rough indicator of how easily an attentive target
	// should be able to spot this pretext: "low", "medium", or "high"
	// (high difficulty = hardest to spot, most convincing).
	Difficulty string `json:"difficulty"`

	// Email content. Uses the same {{.FirstName}}, {{.URL}}, {{.Tracker}},
	// etc. variables as any other HookLine template (see
	// models.PhishingTemplateContext) plus the {{qrcode .URL}} helper.
	Subject            string `json:"subject"`
	EnvelopeSenderHint string `json:"envelope_sender_hint"`
	EmailText          string `json:"email_text"`
	EmailHTML          string `json:"email_html"`

	// Landing page content, if this pretext uses one (e.g. credential
	// harvesting). Leave HasLandingPage false for pretexts that work
	// purely over email (e.g. CEO fraud, which asks for a reply).
	HasLandingPage     bool   `json:"has_landing_page"`
	LandingPageHTML    string `json:"landing_page_html,omitempty"`
	CaptureCredentials bool   `json:"capture_credentials"`
	CapturePasswords   bool   `json:"capture_passwords"`
	RedirectURL        string `json:"redirect_url,omitempty"`

	// FollowUpEmailHTML, if set, is an awareness email the operator can
	// send afterwards explaining that the message was a simulation (see
	// the awareness module). Empty if this pretext has none.
	FollowUpEmailHTML string `json:"follow_up_email_html,omitempty"`

	// Operator-facing guidance (the in-app "Attack Playbook").
	OSINTTips    []string `json:"osint_tips"`
	PretextNotes string   `json:"pretext_notes"`

	// Target-facing awareness content, shown on the "you were phished"
	// page after a click/submission.
	AwarenessTitle    string   `json:"awareness_title"`
	AwarenessRedFlags []string `json:"awareness_red_flags"`
}

// All returns every entry in the attack template library, in a stable
// order (the order they're defined in this package).
func All() []Template {
	return append([]Template{}, all...)
}

// Get returns the library entry with the given key, and whether it exists.
func Get(key string) (Template, bool) {
	for _, t := range all {
		if t.Key == key {
			return t, true
		}
	}
	return Template{}, false
}

var all = []Template{
	payrollDE,
	itSupportPasswordReset,
	ceoFraud,
	parcelNotification,
	qrishing,
	credentialHarvesterM365,
	credentialHarvesterGoogle,
	credentialHarvesterVPN,
}
