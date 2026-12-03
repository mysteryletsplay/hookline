package library

import (
	"bytes"
	"strings"
	"testing"
	"text/template"

	"github.com/hookline/hookline/internal/models"
)

func TestRenderAwarenessHTML(t *testing.T) {
	tpl := Template{
		AwarenessTitle: "Test Pretext war eine Übung",
		AwarenessRedFlags: []string{
			"Erstes Warnzeichen",
			"Zweites <Warnzeichen> & \"Anführungszeichen\"",
		},
	}
	got := tpl.RenderAwarenessHTML()

	if !strings.Contains(got, "Test Pretext war eine Übung") {
		t.Fatal("rendered HTML is missing the AwarenessTitle")
	}
	if !strings.Contains(got, "<li>Erstes Warnzeichen</li>") {
		t.Fatal("rendered HTML is missing the first red flag")
	}
	// The second flag's HTML-special characters must be escaped, since
	// they're spliced into an HTML document.
	if !strings.Contains(got, "Zweites &lt;Warnzeichen&gt; &amp; &#34;Anführungszeichen&#34;") {
		t.Fatalf("red flag with special characters was not HTML-escaped: %s", got)
	}
	if strings.Contains(got, "<Warnzeichen>") {
		t.Fatal("red flag HTML was not escaped - raw tag leaked into the page")
	}
	// Two red flags should produce two quiz checkboxes.
	if n := strings.Count(got, `data-flag="`); n != 2 {
		t.Fatalf("expected 2 quiz checkboxes, found %d", n)
	}
	if !strings.Contains(got, "var total = 2;") {
		t.Fatalf("expected quiz total of 2, got: %s", got)
	}

	// The result must itself be a valid HookLine template.
	if err := models.ValidateTemplate(got); err != nil {
		t.Fatalf("RenderAwarenessHTML produced an invalid template: %v", err)
	}

	// And it must render correctly end-to-end through the same
	// text/template execution models.ExecuteTemplate uses, with
	// {{.FirstName}} substituted exactly like any other template field.
	parsed, err := template.New("awareness").Parse(got)
	if err != nil {
		t.Fatalf("error parsing rendered awareness HTML: %v", err)
	}
	var buf bytes.Buffer
	if err := parsed.Execute(&buf, struct{ FirstName string }{FirstName: "Anna"}); err != nil {
		t.Fatalf("error executing rendered awareness HTML: %v", err)
	}
	rendered := buf.String()
	if !strings.Contains(rendered, "Hallo Anna,") {
		t.Fatalf("expected {{.FirstName}} to be substituted, got: %s", rendered)
	}
}

func TestRenderAwarenessHTMLNoRedFlags(t *testing.T) {
	tpl := Template{AwarenessTitle: "No flags"}
	got := tpl.RenderAwarenessHTML()
	if err := models.ValidateTemplate(got); err != nil {
		t.Fatalf("RenderAwarenessHTML produced an invalid template with no red flags: %v", err)
	}
	if !strings.Contains(got, "var total = 0;") {
		t.Fatalf("expected quiz total of 0, got: %s", got)
	}
}
