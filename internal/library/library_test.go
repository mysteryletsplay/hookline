package library

import (
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/models"
)

// TestAllEntriesAreWellFormed renders every library entry's templated
// fields through the exact same validation the real Template/Page models
// apply (models.ValidateTemplate), so a typo'd {{.Field}} or unbalanced
// template action in any of the library content is caught here instead of
// surfacing as a 500 the first time someone imports it.
func TestAllEntriesAreWellFormed(t *testing.T) {
	entries := All()
	if len(entries) == 0 {
		t.Fatal("expected at least one library entry")
	}

	seenKeys := map[string]bool{}
	for _, tpl := range entries {
		tpl := tpl
		t.Run(tpl.Key, func(t *testing.T) {
			if tpl.Key == "" {
				t.Fatal("entry has an empty Key")
			}
			if seenKeys[tpl.Key] {
				t.Fatalf("duplicate Key %q", tpl.Key)
			}
			seenKeys[tpl.Key] = true

			if tpl.Name == "" || tpl.Category == "" || tpl.Description == "" {
				t.Fatal("entry is missing Name/Category/Description")
			}
			if tpl.Subject == "" {
				t.Fatal("entry is missing Subject")
			}
			if tpl.EmailText == "" && tpl.EmailHTML == "" {
				t.Fatal("entry has neither EmailText nor EmailHTML")
			}

			for field, value := range map[string]string{
				"Subject":   tpl.Subject,
				"EmailText": tpl.EmailText,
				"EmailHTML": tpl.EmailHTML,
			} {
				if value == "" {
					continue
				}
				if err := models.ValidateTemplate(value); err != nil {
					t.Fatalf("%s: %v", field, err)
				}
			}

			if tpl.FollowUpEmailHTML != "" {
				if err := models.ValidateTemplate(tpl.FollowUpEmailHTML); err != nil {
					t.Fatalf("FollowUpEmailHTML: %v", err)
				}
			}

			if tpl.HasLandingPage {
				if tpl.LandingPageHTML == "" {
					t.Fatal("HasLandingPage is true but LandingPageHTML is empty")
				}
				if err := models.ValidateTemplate(tpl.LandingPageHTML); err != nil {
					t.Fatalf("LandingPageHTML: %v", err)
				}
				if err := models.ValidateTemplate(tpl.RedirectURL); err != nil {
					t.Fatalf("RedirectURL: %v", err)
				}
				if !strings.Contains(tpl.LandingPageHTML, "<form") {
					t.Fatal("HasLandingPage is true but LandingPageHTML has no <form>")
				}
				if tpl.CaptureCredentials && !strings.Contains(tpl.LandingPageHTML, `name="username"`) {
					t.Fatal(`CaptureCredentials is true but no input name="username" found`)
				}
				if tpl.CapturePasswords && !strings.Contains(tpl.LandingPageHTML, `name="password"`) {
					t.Fatal(`CapturePasswords is true but no input name="password" found`)
				}
			} else if tpl.LandingPageHTML != "" {
				t.Fatal("HasLandingPage is false but LandingPageHTML is set")
			}

			if len(tpl.AwarenessRedFlags) == 0 {
				t.Fatal("entry has no AwarenessRedFlags")
			}
			if tpl.AwarenessTitle == "" {
				t.Fatal("entry has no AwarenessTitle")
			}

			// RenderAwarenessHTML splices AwarenessTitle/AwarenessRedFlags
			// into a template that's later executed with
			// models.ExecuteTemplate (see Page.AwarenessHTML). If either
			// field ever contained a literal "{{" (the same class of bug
			// fixed earlier in PretextNotes/OSINTTips), it would corrupt
			// the generated template - catch that here, not at import time.
			awarenessHTML := tpl.RenderAwarenessHTML()
			if err := models.ValidateTemplate(awarenessHTML); err != nil {
				t.Fatalf("RenderAwarenessHTML produced an invalid template: %v", err)
			}
			if strings.Contains(tpl.AwarenessTitle, "{{") || strings.Contains(tpl.AwarenessTitle, "}}") {
				t.Fatal("AwarenessTitle contains literal template syntax")
			}
			for _, flag := range tpl.AwarenessRedFlags {
				if strings.Contains(flag, "{{") || strings.Contains(flag, "}}") {
					t.Fatalf("AwarenessRedFlags entry contains literal template syntax: %q", flag)
				}
			}
		})
	}
}

// TestGet exercises the lookup helper against a real and a bogus key.
func TestGet(t *testing.T) {
	if _, ok := Get("does-not-exist"); ok {
		t.Fatal("expected ok=false for a bogus key")
	}
	want := All()[0]
	got, ok := Get(want.Key)
	if !ok {
		t.Fatalf("expected to find key %q", want.Key)
	}
	if got.Key != want.Key {
		t.Fatalf("got key %q, want %q", got.Key, want.Key)
	}
}
