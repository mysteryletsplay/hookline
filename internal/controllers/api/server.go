package api

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hookline/hookline/internal/fido2"
	mid "github.com/hookline/hookline/internal/middleware"
	"github.com/hookline/hookline/internal/middleware/ratelimit"
	"github.com/hookline/hookline/internal/models"
	"github.com/hookline/hookline/internal/worker"
)

// ServerOption is an option to apply to the API server.
type ServerOption func(*Server)

// Server represents the routes and functionality of the Gophish API.
// It's not a server in the traditional sense, in that it isn't started and
// stopped. Rather, it's meant to be used as an http.Handler in the
// AdminServer.
type Server struct {
	handler http.Handler
	worker  worker.Worker
	limiter *ratelimit.PostLimiter
	// oauthStates holds the mailbox OAuth2 sign-ins in progress.
	oauthStates *oauthStates
	// ceremonies holds the WebAuthn challenges waiting for an answer.
	ceremonies *fido2.Store
}

// NewServer returns a new instance of the API handler with the provided
// options applied.
func NewServer(options ...ServerOption) *Server {
	defaultWorker, _ := worker.New()
	defaultLimiter := ratelimit.NewPostLimiter()
	as := &Server{
		worker:      defaultWorker,
		limiter:     defaultLimiter,
		oauthStates: newOAuthStates(),
		ceremonies:  fido2.NewStore(),
	}
	for _, opt := range options {
		opt(as)
	}
	as.registerRoutes()
	return as
}

// WithWorker is an option that sets the background worker.
func WithWorker(w worker.Worker) ServerOption {
	return func(as *Server) {
		as.worker = w
	}
}

func WithLimiter(limiter *ratelimit.PostLimiter) ServerOption {
	return func(as *Server) {
		as.limiter = limiter
	}
}

func (as *Server) registerRoutes() {
	root := mux.NewRouter()
	root = root.StrictSlash(true)
	// /api/login is registered on root BEFORE the /api/ subrouter below, and
	// as.handler is root (not the subrouter) — so this route is reached
	// without passing through RequireAPIKey, which a caller exchanging
	// credentials for an API key cannot yet present.
	root.HandleFunc("/api/login", as.Login).Methods("POST", "OPTIONS")
	// The second login step: its single-use token stands for the password
	// that was already checked.
	root.HandleFunc("/api/login/webauthn", as.LoginWebAuthn).Methods("POST", "OPTIONS")
	// Neither can the provider's redirect at the end of an OAuth2 sign-in;
	// its single-use state takes the place of the API key.
	root.HandleFunc(OAuthCallbackPath, as.IMAPOAuthCallback).Methods("GET")
	router := root.PathPrefix("/api/").Subrouter()
	router.Use(mid.RequireAPIKey)
	router.Use(mid.EnforceViewOnly)
	router.HandleFunc("/imap/", as.IMAPServer)
	router.HandleFunc("/imap/validate", as.IMAPServerValidate)
	router.HandleFunc("/imap/oauth/authorize", as.IMAPOAuthAuthorize)
	router.HandleFunc("/imap/oauth/disconnect", as.IMAPOAuthDisconnect)
	router.HandleFunc("/reset", as.Reset)
	router.HandleFunc("/logout", as.Logout)
	router.HandleFunc("/webauthn/credentials", as.WebAuthnCredentials)
	router.HandleFunc("/webauthn/credentials/{id:[0-9]+}", as.WebAuthnCredential)
	router.HandleFunc("/webauthn/register/begin", as.WebAuthnRegisterBegin)
	router.HandleFunc("/webauthn/register/finish", as.WebAuthnRegisterFinish)
	router.HandleFunc("/campaigns/", as.Campaigns)
	router.HandleFunc("/campaigns/summary", as.CampaignsSummary)
	router.HandleFunc("/campaigns/{id:[0-9]+}", as.Campaign)
	router.HandleFunc("/campaigns/{id:[0-9]+}/results", as.CampaignResults)
	router.HandleFunc("/campaigns/{id:[0-9]+}/summary", as.CampaignSummary)
	// Completing a campaign is a GET for historical reasons, so the global
	// read-only check does not cover it.
	router.HandleFunc("/campaigns/{id:[0-9]+}/complete", mid.Use(as.CampaignComplete, mid.RequirePermission(models.PermissionModifyObjects)))
	router.HandleFunc("/campaigns/{id:[0-9]+}/scrub", as.CampaignScrub)
	router.HandleFunc("/campaigns/{id:[0-9]+}/tags", as.CampaignTags)
	router.HandleFunc("/campaigns/{id:[0-9]+}/phishscale", as.CampaignPhishScale)
	router.HandleFunc("/campaigns/{id:[0-9]+}/positions", as.CampaignPositionStats)
	router.HandleFunc("/campaigns/{id:[0-9]+}/export.pdf", as.CampaignExportPDF)
	router.HandleFunc("/campaigns/{id:[0-9]+}/export.xlsx", as.CampaignExportExcel)
	router.HandleFunc("/reports/recipient-history", as.RecipientHistory)
	router.HandleFunc("/reports/analytics", as.Analytics)
	router.HandleFunc("/reports/phish-scale", as.PhishScaleTrend)
	router.HandleFunc("/tags/", as.Tags)
	router.HandleFunc("/tags/{id:[0-9]+}", as.Tag)
	router.HandleFunc("/content-packs/export", as.ContentPackExport)
	router.HandleFunc("/content-packs/import", as.ContentPackImport)
	router.HandleFunc("/groups/", as.Groups)
	router.HandleFunc("/groups/summary", as.GroupsSummary)
	router.HandleFunc("/groups/{id:[0-9]+}", as.Group)
	router.HandleFunc("/groups/{id:[0-9]+}/summary", as.GroupSummary)
	router.HandleFunc("/attachments/inspect", as.AttachmentInspect)
	router.HandleFunc("/templates/", as.Templates)
	router.HandleFunc("/templates/{id:[0-9]+}", as.Template)
	router.HandleFunc("/pages/", as.Pages)
	router.HandleFunc("/pages/{id:[0-9]+}", as.Page)
	router.HandleFunc("/smtp/", as.SendingProfiles)
	router.HandleFunc("/smtp/{id:[0-9]+}", as.SendingProfile)
	router.HandleFunc("/library/", as.Library)
	router.HandleFunc("/library/{key}", as.LibraryEntry)
	router.HandleFunc("/library/{key}/import", as.LibraryImport)
	router.HandleFunc("/users/", mid.Use(as.Users, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/users/{id:[0-9]+}", mid.Use(as.User))
	router.HandleFunc("/users/{id:[0-9]+}/webauthn", mid.Use(as.UserWebAuthnReset, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/organizations/", mid.Use(as.Organizations, mid.RequirePermission(models.PermissionManageOrganizations)))
	router.HandleFunc("/organizations/{id:[0-9]+}", mid.Use(as.Organization, mid.RequirePermission(models.PermissionManageOrganizations)))
	router.HandleFunc("/organizations/me", as.CurrentOrganization)
	router.HandleFunc("/organizations/me/security", mid.Use(as.OrganizationSecurity, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/organizations/overview", mid.Use(as.OrganizationsOverview, mid.RequirePermission(models.PermissionManageOrganizations)))
	router.HandleFunc("/util/send_test_email", as.SendTestEmail)
	router.HandleFunc("/import/group", as.ImportGroup)
	router.HandleFunc("/import/email", as.ImportEmail)
	router.HandleFunc("/import/site", as.ImportSite)
	// Webhooks are instance-wide: every campaign event of every
	// organization is delivered to each of them. Only a Super Admin may
	// manage them.
	router.HandleFunc("/webhooks/", mid.Use(as.Webhooks, mid.RequirePermission(models.PermissionManageOrganizations)))
	router.HandleFunc("/webhooks/{id:[0-9]+}/validate", mid.Use(as.ValidateWebhook, mid.RequirePermission(models.PermissionManageOrganizations)))
	router.HandleFunc("/webhooks/{id:[0-9]+}", mid.Use(as.Webhook, mid.RequirePermission(models.PermissionManageOrganizations)))
	as.handler = root
}

func (as *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	as.handler.ServeHTTP(w, r)
}
