package models

import (
	"net/http"

	"golang.org/x/oauth2"
)

// UseOAuthProviderForTesting points the mailbox OAuth2 flow at a local
// stand-in for the provider and returns a func that restores the real one.
func UseOAuthProviderForTesting(authURL, tokenURL string, client *http.Client) (restore func()) {
	prevEndpoint, prevClient := oauthEndpoint, oauthHTTPClient
	oauthEndpoint = func(im *IMAP) (oauth2.Endpoint, error) {
		return oauth2.Endpoint{AuthURL: authURL, TokenURL: tokenURL, AuthStyle: oauth2.AuthStyleInParams}, nil
	}
	oauthHTTPClient = func() *http.Client { return client }
	return func() { oauthEndpoint, oauthHTTPClient = prevEndpoint, prevClient }
}
