package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/config"
	ctx "github.com/hookline/hookline/internal/context"
	"github.com/hookline/hookline/internal/library"
	"github.com/hookline/hookline/internal/models"
)

// Content packs carry email templates and landing pages from one HookLine
// instance or organization to another as a single JSON document. Ported
// from Gophish-NG; the format is the same ("format_version": "1", the
// same field names), so its packs can be imported here.
//
// A pack holds no ids, owners or organizations: everything in it is
// created anew in the organization the importing user works in.

// contentPackFormatVersion is the only format this server writes and reads.
const contentPackFormatVersion = "1"

// The limits of one import. A pack is content written by someone else, so
// it is bounded like any upload.
const (
	contentPackMaxBytes = 32 << 20
	contentPackMaxItems = 200
)

// ContentPack is the export/import document.
type ContentPack struct {
	FormatVersion string         `json:"format_version"`
	Name          string         `json:"name,omitempty"`
	Generator     string         `json:"generator,omitempty"`
	ExportedDate  *time.Time     `json:"exported_date,omitempty"`
	Templates     []PackTemplate `json:"templates"`
	Pages         []PackPage     `json:"pages"`
}

// PackTemplate is an email template inside a content pack.
type PackTemplate struct {
	Name           string              `json:"name"`
	EnvelopeSender string              `json:"envelope_sender"`
	Subject        string              `json:"subject"`
	Text           string              `json:"text"`
	HTML           string              `json:"html"`
	Attachments    []models.Attachment `json:"attachments"`
	Tags           []string            `json:"tags"`
}

// PackPage is a landing page inside a content pack.
type PackPage struct {
	Name               string   `json:"name"`
	HTML               string   `json:"html"`
	CaptureCredentials bool     `json:"capture_credentials"`
	CapturePasswords   bool     `json:"capture_passwords"`
	RedirectURL        string   `json:"redirect_url"`
	AwarenessEnabled   bool     `json:"awareness_enabled"`
	AwarenessHTML      string   `json:"awareness_html"`
	Tags               []string `json:"tags"`
}

func packTemplate(t models.Template) PackTemplate {
	attachments := t.Attachments
	if attachments == nil {
		attachments = []models.Attachment{}
	}
	tags := t.Tags
	if tags == nil {
		tags = []string{}
	}
	return PackTemplate{
		Name: t.Name, EnvelopeSender: t.EnvelopeSender, Subject: t.Subject,
		Text: t.Text, HTML: t.HTML, Attachments: attachments, Tags: tags,
	}
}

func packPage(p models.Page) PackPage {
	tags := p.Tags
	if tags == nil {
		tags = []string{}
	}
	return PackPage{
		Name: p.Name, HTML: p.HTML, CaptureCredentials: p.CaptureCredentials,
		CapturePasswords: p.CapturePasswords, RedirectURL: p.RedirectURL,
		AwarenessEnabled: p.AwarenessEnabled, AwarenessHTML: p.AwarenessHTML, Tags: tags,
	}
}

// parseIDList reads a comma-separated list of ids from a query parameter.
func parseIDList(raw string) ([]int64, error) {
	ids := []int64{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("%q is not an id", part)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ContentPackExport handles GET /api/content-packs/export. The query names
// what goes into the pack:
//
//	templates=1,2   email templates of the organization, or "all"
//	pages=3         landing pages of the organization, or "all"
//	library=key,... entries of the built-in library
//	name=...        an optional title for the pack
//
// It is a read, so an auditor may use it. Anything that is not found in
// the caller's organization fails the whole export with 404.
func (as *Server) ContentPackExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	oid := ctx.Get(r, "organization_id").(int64)
	q := r.URL.Query()
	now := time.Now().UTC()
	pack := ContentPack{
		FormatVersion: contentPackFormatVersion,
		Name:          strings.TrimSpace(q.Get("name")),
		Generator:     "HookLine " + config.Version,
		ExportedDate:  &now,
		Templates:     []PackTemplate{},
		Pages:         []PackPage{},
	}
	bad := func(msg string, status int) {
		JSONResponse(w, models.Response{Success: false, Message: msg}, status)
	}

	if q.Get("templates") == "all" {
		ts, err := models.GetTemplates(oid)
		if err != nil {
			bad("Error reading templates", http.StatusInternalServerError)
			return
		}
		for _, t := range ts {
			pack.Templates = append(pack.Templates, packTemplate(t))
		}
	} else {
		ids, err := parseIDList(q.Get("templates"))
		if err != nil {
			bad("templates: "+err.Error(), http.StatusBadRequest)
			return
		}
		for _, id := range ids {
			t, err := models.GetTemplate(id, oid)
			if err != nil {
				bad(fmt.Sprintf("Template %d not found", id), http.StatusNotFound)
				return
			}
			pack.Templates = append(pack.Templates, packTemplate(t))
		}
	}

	if q.Get("pages") == "all" {
		ps, err := models.GetPages(oid)
		if err != nil {
			bad("Error reading landing pages", http.StatusInternalServerError)
			return
		}
		for _, p := range ps {
			pack.Pages = append(pack.Pages, packPage(p))
		}
	} else {
		ids, err := parseIDList(q.Get("pages"))
		if err != nil {
			bad("pages: "+err.Error(), http.StatusBadRequest)
			return
		}
		for _, id := range ids {
			p, err := models.GetPage(id, oid)
			if err != nil {
				bad(fmt.Sprintf("Landing page %d not found", id), http.StatusNotFound)
				return
			}
			pack.Pages = append(pack.Pages, packPage(p))
		}
	}

	for _, key := range strings.Split(q.Get("library"), ",") {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		entry, ok := library.Get(key)
		if !ok {
			bad(fmt.Sprintf("Library entry %q not found", key), http.StatusNotFound)
			return
		}
		pack.Templates = append(pack.Templates, packTemplate(libraryEmail(entry)))
		if entry.HasLandingPage {
			pack.Pages = append(pack.Pages, packPage(libraryPage(entry)))
		}
		if entry.FollowUpEmailHTML != "" {
			pack.Templates = append(pack.Templates, packTemplate(libraryFollowUp(entry)))
		}
	}

	if len(pack.Templates)+len(pack.Pages) == 0 {
		bad("Nothing to export: name templates, pages or library entries", http.StatusBadRequest)
		return
	}
	record(r, audit.EventContentPackExported, nil, map[string]any{
		"templates": len(pack.Templates), "pages": len(pack.Pages)})
	w.Header().Set("Content-Disposition", `attachment; filename="hookline-content-pack.json"`)
	JSONResponse(w, pack, http.StatusOK)
}

type contentPackRename struct {
	Original string `json:"original"`
	New      string `json:"new"`
}

type contentPackImportResult struct {
	TemplatesImported []string            `json:"templates_imported"`
	PagesImported     []string            `json:"pages_imported"`
	Renamed           []contentPackRename `json:"renamed"`
	Errors            []string            `json:"errors"`
}

// ContentPackImport handles POST /api/content-packs/import. Every template
// and page of the pack is created in the organization the caller works in.
// A name that is taken gets a numbered suffix ("Name (2)") instead of
// failing, and one entry that cannot be saved does not stop the others.
func (as *Server) ContentPackImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	pack := ContentPack{}
	r.Body = http.MaxBytesReader(w, r.Body, contentPackMaxBytes)
	if err := json.NewDecoder(r.Body).Decode(&pack); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Not a content pack: invalid JSON or larger than 32 MB"}, http.StatusBadRequest)
		return
	}
	if pack.FormatVersion != contentPackFormatVersion {
		JSONResponse(w, models.Response{Success: false, Message: "Unsupported content pack format_version"}, http.StatusBadRequest)
		return
	}
	if len(pack.Templates) > contentPackMaxItems || len(pack.Pages) > contentPackMaxItems {
		JSONResponse(w, models.Response{Success: false, Message: "A content pack can hold at most 200 templates and 200 pages"}, http.StatusBadRequest)
		return
	}
	oid := ctx.Get(r, "organization_id").(int64)
	uid := ctx.Get(r, "user_id").(int64)
	result := contentPackImportResult{
		TemplatesImported: []string{},
		PagesImported:     []string{},
		Renamed:           []contentPackRename{},
		Errors:            []string{},
	}

	for _, pt := range pack.Templates {
		original := strings.TrimSpace(pt.Name)
		name, err := uniqueTemplateName(original, oid)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("template %q: %s", original, err.Error()))
			continue
		}
		t := models.Template{
			UserId: uid, OrganizationId: oid, Name: name,
			EnvelopeSender: pt.EnvelopeSender, Subject: pt.Subject, Text: pt.Text, HTML: pt.HTML,
			Attachments: pt.Attachments, Tags: importedTags(pt.Tags), ModifiedDate: time.Now().UTC(),
		}
		if err := models.PostTemplate(&t); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("template %q: %s", original, err.Error()))
			continue
		}
		if name != original {
			result.Renamed = append(result.Renamed, contentPackRename{Original: original, New: name})
		}
		result.TemplatesImported = append(result.TemplatesImported, name)
	}

	for _, pp := range pack.Pages {
		original := strings.TrimSpace(pp.Name)
		name, err := uniquePageName(original, oid)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("page %q: %s", original, err.Error()))
			continue
		}
		p := models.Page{
			UserId: uid, OrganizationId: oid, Name: name, HTML: pp.HTML,
			CaptureCredentials: pp.CaptureCredentials, CapturePasswords: pp.CapturePasswords,
			RedirectURL: pp.RedirectURL, AwarenessEnabled: pp.AwarenessEnabled, AwarenessHTML: pp.AwarenessHTML,
			Tags: importedTags(pp.Tags), ModifiedDate: time.Now().UTC(),
		}
		if err := models.PostPage(&p); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("page %q: %s", original, err.Error()))
			continue
		}
		if name != original {
			result.Renamed = append(result.Renamed, contentPackRename{Original: original, New: name})
		}
		result.PagesImported = append(result.PagesImported, name)
	}

	record(r, audit.EventContentPackImported, nil, map[string]any{
		"templates": len(result.TemplatesImported), "pages": len(result.PagesImported),
		"errors": len(result.Errors), "pack": pack.Name})
	JSONResponse(w, result, http.StatusOK)
}

// importedTags returns the tags of a pack entry as a list that is never
// nil, so that the new object gets exactly these tags.
func importedTags(tags []string) []string {
	if tags == nil {
		return []string{}
	}
	return tags
}
