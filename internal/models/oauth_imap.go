package models

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/hookline/hookline/internal/crypto"
	"github.com/hookline/hookline/internal/dialer"
	log "github.com/hookline/hookline/internal/logger"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

// OAuth2 for the reporting mailbox, ported from Gophish-NG. HookLine
// supports Microsoft 365 and Google only (no freely configurable token
// endpoint), and stores the client secret and the tokens with
// internal/crypto.

// ErrOAuthNotConnected is returned when the mailbox is set to OAuth2 but
// nobody has connected an account yet.
var ErrOAuthNotConnected = errors.New("No OAuth2 account connected: use \"Connect account\" in the reporting mailbox settings")

// tokenExpiryMargin is how long before its expiry an access token is
// refreshed, so that it does not expire in the middle of a poll.
const tokenExpiryMargin = 2 * time.Minute

// oauthScopes are the scopes IMAP access needs at each provider.
var oauthScopes = map[string][]string{
	OAuthProviderMicrosoft: {"https://outlook.office.com/IMAP.AccessAsUser.All", "offline_access"},
	OAuthProviderGoogle:    {"https://mail.google.com/"},
}

// oauthEndpoint returns the authorization and token endpoint of the
// mailbox's provider. A variable so that tests can point it at a local
// server.
var oauthEndpoint = func(im *IMAP) (oauth2.Endpoint, error) {
	switch im.OAuthProvider {
	case OAuthProviderMicrosoft:
		return endpoints.AzureAD(im.OAuthTenantID), nil
	case OAuthProviderGoogle:
		return endpoints.Google, nil
	default:
		return oauth2.Endpoint{}, ErrInvalidOAuthProvider
	}
}

// oauthHTTPClient is the client for requests to the token endpoint. It
// dials through the same restricted dialer as SMTP and IMAP, and honours
// the proxy settings of the environment. A variable for tests.
var oauthHTTPClient = func() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy:       http.ProxyFromEnvironment,
			DialContext: dialer.Dialer().DialContext,
		},
	}
}

func oauthContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, oauthHTTPClient())
}

// OAuthConfig builds the oauth2.Config for the mailbox's provider.
func OAuthConfig(im *IMAP, redirectURL string) (*oauth2.Config, error) {
	endpoint, err := oauthEndpoint(im)
	if err != nil {
		return nil, err
	}
	return &oauth2.Config{
		ClientID:     im.OAuthClientID,
		ClientSecret: im.OAuthClientSecret,
		RedirectURL:  redirectURL,
		Scopes:       oauthScopes[im.OAuthProvider],
		Endpoint:     endpoint,
	}, nil
}

// OAuthAuthCodeURL returns the address of the provider's consent screen.
// Microsoft is asked to let the user pick the account; Google is asked for
// offline access and fresh consent, without which it issues no refresh
// token.
func OAuthAuthCodeURL(im *IMAP, redirectURL, state string) (string, error) {
	oauthConf, err := OAuthConfig(im, redirectURL)
	if err != nil {
		return "", err
	}
	opts := []oauth2.AuthCodeOption{oauth2.AccessTypeOffline, oauth2.ApprovalForce}
	if im.OAuthProvider == OAuthProviderMicrosoft {
		opts = []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("prompt", "select_account")}
	}
	return oauthConf.AuthCodeURL(state, opts...), nil
}

// ExchangeOAuthCode exchanges the authorization code of the callback for
// tokens.
func ExchangeOAuthCode(ctx context.Context, im *IMAP, redirectURL, code string) (*oauth2.Token, error) {
	oauthConf, err := OAuthConfig(im, redirectURL)
	if err != nil {
		return nil, err
	}
	return oauthConf.Exchange(oauthContext(ctx), code)
}

// StoreOAuthToken encrypts the token and saves it on the user's mailbox,
// after the first exchange or a later refresh. A refresh that returns no
// new refresh token keeps the stored one.
func StoreOAuthToken(im *IMAP, tok *oauth2.Token) error {
	if !crypto.Enabled() {
		return ErrOAuthNeedsEncryption
	}
	access, err := crypto.Encrypt(tok.AccessToken)
	if err != nil {
		return err
	}
	var expiry *time.Time
	if !tok.Expiry.IsZero() {
		t := tok.Expiry.UTC()
		expiry = &t
	}
	updates := map[string]interface{}{
		"oauth_access_token": access,
		"oauth_token_expiry": expiry,
	}
	refresh := im.OAuthRefreshToken
	if tok.RefreshToken != "" {
		if refresh, err = crypto.Encrypt(tok.RefreshToken); err != nil {
			return err
		}
		updates["oauth_refresh_token"] = refresh
	}
	// The imap table has no primary key, so the row is addressed by user.
	if err := db.Model(&IMAP{}).Where("user_id = ?", im.UserId).Updates(updates).Error; err != nil {
		return err
	}
	im.OAuthAccessToken, im.OAuthTokenExpiry, im.OAuthRefreshToken = access, expiry, refresh
	im.OAuthConnected = refresh != ""
	return nil
}

// DisconnectOAuth forgets the connected account of the user's mailbox.
func DisconnectOAuth(uid int64) error {
	return db.Model(&IMAP{}).Where("user_id = ?", uid).Updates(map[string]interface{}{
		"oauth_access_token":  "",
		"oauth_refresh_token": "",
		"oauth_token_expiry":  nil,
	}).Error
}

// GetValidAccessToken returns an access token that is valid right now,
// refreshing and saving it when the stored one has expired or is about to.
func GetValidAccessToken(ctx context.Context, im *IMAP) (string, error) {
	if im.OAuthRefreshToken == "" {
		return "", ErrOAuthNotConnected
	}
	if im.OAuthAccessToken != "" && im.OAuthTokenExpiry != nil && time.Until(*im.OAuthTokenExpiry) > tokenExpiryMargin {
		return crypto.Decrypt(im.OAuthAccessToken)
	}
	refresh, err := crypto.Decrypt(im.OAuthRefreshToken)
	if err != nil {
		return "", err
	}
	oauthConf, err := OAuthConfig(im, "")
	if err != nil {
		return "", err
	}
	tok, err := oauthConf.TokenSource(oauthContext(ctx), &oauth2.Token{RefreshToken: refresh}).Token()
	if err != nil {
		return "", err
	}
	if err := StoreOAuthToken(im, tok); err != nil {
		// Still good for this poll; it is refreshed again next time.
		log.Error("Unable to save the refreshed OAuth2 token: ", err.Error())
	}
	return tok.AccessToken, nil
}
