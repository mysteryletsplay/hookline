package api

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	ctx "github.com/hookline/hookline/internal/context"
	"github.com/hookline/hookline/internal/library"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
	"gorm.io/gorm"
)

// Library handles requests for the /api/library/ endpoint — listing the
// built-in attack template library. The library itself is read-only and
// isn't tied to any user; only Import (below) writes anything.
func (as *Server) Library(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	entries := library.All()
	out := make([]libraryEntryResponse, len(entries))
	for i, e := range entries {
		out[i] = newLibraryEntryResponse(e)
	}
	JSONResponse(w, out, http.StatusOK)
}

// libraryEntryResponse is a library entry as the API returns it: the entry
// itself plus the awareness page an import would generate for it, so the
// dashboard can preview that page before anything is imported.
type libraryEntryResponse struct {
	library.Template
	AwarenessPageHTML string `json:"awareness_page_html,omitempty"`
}

func newLibraryEntryResponse(t library.Template) libraryEntryResponse {
	resp := libraryEntryResponse{Template: t}
	if t.HasLandingPage {
		resp.AwarenessPageHTML = t.RenderAwarenessHTML()
	}
	return resp
}

// LibraryEntry handles requests for the /api/library/{key} endpoint.
func (as *Server) LibraryEntry(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	key := mux.Vars(r)["key"]
	tpl, ok := library.Get(key)
	if !ok {
		JSONResponse(w, models.Response{Success: false, Message: "Library entry not found"}, http.StatusNotFound)
		return
	}
	JSONResponse(w, newLibraryEntryResponse(tpl), http.StatusOK)
}

// libraryImportResponse reports what Import created, so the frontend can
// jump straight to editing the new Template/Page.
type libraryImportResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	TemplateID   int64  `json:"template_id,omitempty"`
	TemplateName string `json:"template_name,omitempty"`
	PageID       int64  `json:"page_id,omitempty"`
	PageName     string `json:"page_name,omitempty"`
	FollowUpID   int64  `json:"follow_up_template_id,omitempty"`
	FollowUpName string `json:"follow_up_template_name,omitempty"`
}

// The values of the import endpoint's optional "part" query parameter.
const (
	libraryPartEmail = "email"
	libraryPartPage  = "page"
)

// LibraryImport handles requests for the /api/library/{key}/import
// endpoint. It copies a library entry into a real Template (and, if the
// entry has one, a Page, plus an awareness follow-up Template) owned by
// the calling user — from then on it's an ordinary editable
// Template/Page, independent of the library entry it came from.
//
// ?part=email copies only the email (and its follow-up), ?part=page only
// the landing page; without the parameter everything is copied.
func (as *Server) LibraryImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	key := mux.Vars(r)["key"]
	tpl, ok := library.Get(key)
	if !ok {
		JSONResponse(w, models.Response{Success: false, Message: "Library entry not found"}, http.StatusNotFound)
		return
	}
	part := r.URL.Query().Get("part")
	if part != "" && part != libraryPartEmail && part != libraryPartPage {
		JSONResponse(w, models.Response{Success: false, Message: "part must be \"email\" or \"page\""}, http.StatusBadRequest)
		return
	}
	wantEmail := part != libraryPartPage
	wantPage := part != libraryPartEmail
	if !wantEmail && !tpl.HasLandingPage {
		JSONResponse(w, models.Response{Success: false, Message: "This library entry has no landing page"}, http.StatusBadRequest)
		return
	}
	uid := ctx.Get(r, "user_id").(int64)
	oid := ctx.Get(r, "organization_id").(int64)

	resp := libraryImportResponse{Success: true}

	if wantEmail {
		templateName, err := uniqueTemplateName(tpl.Name, oid)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		t := libraryEmail(tpl)
		t.UserId, t.OrganizationId, t.Name = uid, oid, templateName
		if err := models.PostTemplate(&t); err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: "Error creating template: " + err.Error()}, http.StatusInternalServerError)
			return
		}
		resp.TemplateID, resp.TemplateName = t.Id, t.Name
	}

	if wantPage && tpl.HasLandingPage {
		pageName, err := uniquePageName(tpl.Name, oid)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		p := libraryPage(tpl)
		p.UserId, p.OrganizationId, p.Name = uid, oid, pageName
		if err := models.PostPage(&p); err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: "Error creating landing page: " + err.Error()}, http.StatusInternalServerError)
			return
		}
		resp.PageID, resp.PageName = p.Id, p.Name
	}

	if wantEmail && tpl.FollowUpEmailHTML != "" {
		followUpName, err := uniqueTemplateName(libraryFollowUp(tpl).Name, oid)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		f := libraryFollowUp(tpl)
		f.UserId, f.OrganizationId, f.Name = uid, oid, followUpName
		if err := models.PostTemplate(&f); err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: "Error creating follow-up template: " + err.Error()}, http.StatusInternalServerError)
			return
		}
		resp.FollowUpID, resp.FollowUpName = f.Id, f.Name
	}

	resp.Message = "Imported successfully"
	JSONResponse(w, resp, http.StatusCreated)
}

// libraryEmail, libraryPage and libraryFollowUp turn a library entry into
// the template and page an import creates, without an owner. The import
// and the content pack export share them, so that an exported library
// entry is exactly what importing it would have produced.
func libraryEmail(tpl library.Template) models.Template {
	return models.Template{
		Name:    tpl.Name,
		Subject: tpl.Subject,
		Text:    tpl.EmailText,
		HTML:    tpl.EmailHTML,
	}
}

func libraryPage(tpl library.Template) models.Page {
	return models.Page{
		Name:               tpl.Name,
		HTML:               tpl.LandingPageHTML,
		CaptureCredentials: tpl.CaptureCredentials,
		CapturePasswords:   tpl.CapturePasswords,
		RedirectURL:        tpl.RedirectURL,
		// The awareness module: show the target a "you were phished"
		// reveal (with this entry's red flags and a short self-check
		// quiz) once they click/submit, instead of the normal
		// redirect. Enabled by default on import; the operator can
		// turn it off or edit the page like any other.
		AwarenessEnabled: true,
		AwarenessHTML:    tpl.RenderAwarenessHTML(),
	}
}

func libraryFollowUp(tpl library.Template) models.Template {
	return models.Template{
		Name:    tpl.Name + " - Awareness Follow-up",
		Subject: "Sicherheitshinweis zu Ihrer letzten E-Mail",
		HTML:    tpl.FollowUpEmailHTML,
	}
}

// uniqueTemplateName returns base, or base suffixed with " (2)", " (3)",
// etc. if base is already taken by one of the user's templates — so
// importing the same library entry twice doesn't fail with a name
// conflict. Mirrors the GetTemplateByName convention used elsewhere in
// this package: err == nil means a row was found (name taken),
// gorm.ErrRecordNotFound means it's free to use.
func uniqueTemplateName(base string, oid int64) (string, error) {
	name := base
	for i := 2; i < 1000; i++ {
		_, err := models.GetTemplateByName(name, oid)
		if err == gorm.ErrRecordNotFound {
			return name, nil
		}
		if err != nil {
			return "", err
		}
		name = fmt.Sprintf("%s (%d)", base, i)
	}
	return "", fmt.Errorf("could not find a unique name for %q", base)
}

// uniquePageName is uniqueTemplateName's counterpart for Pages.
func uniquePageName(base string, oid int64) (string, error) {
	name := base
	for i := 2; i < 1000; i++ {
		_, err := models.GetPageByName(name, oid)
		if err == gorm.ErrRecordNotFound {
			return name, nil
		}
		if err != nil {
			return "", err
		}
		name = fmt.Sprintf("%s (%d)", base, i)
	}
	return "", fmt.Errorf("could not find a unique name for %q", base)
}
