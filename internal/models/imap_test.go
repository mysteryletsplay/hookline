package models

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/hookline/hookline/internal/crypto"

	check "gopkg.in/check.v1"
)

func (s *ModelsSuite) TestIMAPCredentialsEncryptedAtRest(ch *check.C) {
	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()

	im := IMAP{
		UserId:   1,
		Enabled:  true,
		Host:     "localhost",
		Port:     993,
		Username: "imap-user",
		Password: "imap-secret",
	}
	err = PostIMAP(&im, 1)
	ch.Assert(err, check.Equals, nil)

	// The caller's struct must keep the plaintext it was given.
	ch.Assert(im.Username, check.Equals, "imap-user")
	ch.Assert(im.Password, check.Equals, "imap-secret")

	var rawUsername, rawPassword string
	row := db.Table("imap").Where("user_id = ?", int64(1)).Select("username, password").Row()
	err = row.Scan(&rawUsername, &rawPassword)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(strings.HasPrefix(rawUsername, crypto.Prefix), check.Equals, true)
	ch.Assert(strings.HasPrefix(rawPassword, crypto.Prefix), check.Equals, true)
	ch.Assert(rawPassword, check.Not(check.Equals), "imap-secret")

	got, err := GetIMAP(1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(got), check.Equals, 1)
	ch.Assert(got[0].Username, check.Equals, "imap-user")
	ch.Assert(got[0].Password, check.Equals, "imap-secret")
}

func (s *ModelsSuite) TestIMAPCredentialsPlaintextWithoutKey(ch *check.C) {
	im := IMAP{
		UserId:   1,
		Enabled:  true,
		Host:     "localhost",
		Port:     993,
		Username: "imap-user",
		Password: "imap-plain",
	}
	err := PostIMAP(&im, 1)
	ch.Assert(err, check.Equals, nil)

	var rawPassword string
	row := db.Table("imap").Where("user_id = ?", int64(1)).Select("password").Row()
	err = row.Scan(&rawPassword)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(rawPassword, check.Equals, "imap-plain")
}

// fakeOAuthProvider stands in for the token endpoint of Microsoft or
// Google. It counts the requests and returns a fresh access token each time.
func fakeOAuthProvider(ch *check.C) (requests *int, lastForm *url.Values, done func()) {
	count := 0
	form := url.Values{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		count++
		form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  fmt.Sprintf("access-%d", count),
			"refresh_token": "refresh-rotated",
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	}))
	prevEndpoint, prevClient := oauthEndpoint, oauthHTTPClient
	oauthEndpoint = func(im *IMAP) (oauth2.Endpoint, error) {
		return oauth2.Endpoint{AuthURL: srv.URL + "/authorize", TokenURL: srv.URL + "/token", AuthStyle: oauth2.AuthStyleInParams}, nil
	}
	// The restricted dialer refuses loopback addresses, which is where the
	// fake provider listens.
	oauthHTTPClient = func() *http.Client { return srv.Client() }
	return &count, &form, func() {
		oauthEndpoint, oauthHTTPClient = prevEndpoint, prevClient
		srv.Close()
	}
}

func oauthMailbox() IMAP {
	return IMAP{
		UserId: 1, Enabled: true, Host: "localhost", Port: 993, Username: "reports@example.com",
		AuthType: IMAPAuthTypeOAuth2, OAuthProvider: OAuthProviderMicrosoft, OAuthTenantID: "tenant-1",
		OAuthClientID: "client-1", OAuthClientSecret: "client-secret-value",
	}
}

func (s *ModelsSuite) TestIMAPOAuthValidation(ch *check.C) {
	// Without an encryption key the tokens could only be stored in the clear.
	im := oauthMailbox()
	ch.Assert(PostIMAP(&im, 1), check.Equals, ErrOAuthNeedsEncryption)

	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()

	for _, c := range []struct {
		change func(*IMAP)
		want   error
	}{
		{func(im *IMAP) { im.AuthType = "kerberos" }, ErrIMAPInvalidAuthType},
		{func(im *IMAP) { im.OAuthProvider = "" }, ErrInvalidOAuthProvider},
		{func(im *IMAP) { im.OAuthProvider = "custom" }, ErrInvalidOAuthProvider},
		{func(im *IMAP) { im.OAuthClientID = "" }, ErrOAuthClientIDNotSpecified},
		{func(im *IMAP) { im.OAuthClientSecret = "" }, ErrOAuthClientSecretNotSpecified},
		{func(im *IMAP) { im.OAuthTenantID = "" }, ErrOAuthTenantIDNotSpecified},
		{func(im *IMAP) { im.OAuthProvider = OAuthProviderGoogle; im.OAuthTenantID = "" }, nil},
		// A password is not needed for OAuth2, and still is for basic.
		{func(im *IMAP) { im.Password = "" }, nil},
		{func(im *IMAP) { im.AuthType = IMAPAuthTypeBasic }, ErrIMAPPasswordNotSpecified},
		{func(im *IMAP) { im.AuthType = "" }, ErrIMAPPasswordNotSpecified},
	} {
		im := oauthMailbox()
		c.change(&im)
		ch.Assert(im.Validate(), check.Equals, c.want)
	}
}

func (s *ModelsSuite) TestIMAPOAuthTokensAreStoredEncryptedAndRefreshed(ch *check.C) {
	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()
	requests, form, done := fakeOAuthProvider(ch)
	defer done()

	im := oauthMailbox()
	ch.Assert(PostIMAP(&im, 1), check.Equals, nil)
	ch.Assert(im.OAuthConnected, check.Equals, false)
	_, err = GetValidAccessToken(context.Background(), &im)
	ch.Assert(err, check.Equals, ErrOAuthNotConnected)

	// The callback exchanges the code and stores the tokens.
	tok, err := ExchangeOAuthCode(context.Background(), &im, "https://hookline.example.com/api/imap/oauth/callback", "the-code")
	ch.Assert(err, check.Equals, nil)
	ch.Assert(form.Get("code"), check.Equals, "the-code")
	ch.Assert(form.Get("client_secret"), check.Equals, "client-secret-value")
	ch.Assert(StoreOAuthToken(&im, tok), check.Equals, nil)

	raw := map[string]interface{}{}
	ch.Assert(db.Table("imap").Where("user_id = ?", 1).Take(&raw).Error, check.Equals, nil)
	for _, column := range []string{"oauth_client_secret", "oauth_access_token", "oauth_refresh_token"} {
		value := fmt.Sprint(raw[column])
		ch.Assert(strings.HasPrefix(value, crypto.Prefix), check.Equals, true, check.Commentf("%s is stored as %q", column, value))
	}

	stored, err := GetIMAP(1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(stored[0].OAuthConnected, check.Equals, true)
	ch.Assert(stored[0].OAuthClientSecret, check.Equals, "client-secret-value")

	// A token that is still good is used as it is ...
	token, err := GetValidAccessToken(context.Background(), &stored[0])
	ch.Assert(err, check.Equals, nil)
	ch.Assert(token, check.Equals, "access-1")
	ch.Assert(*requests, check.Equals, 1)

	// ... and one about to expire is refreshed and saved.
	soon := time.Now().Add(30 * time.Second)
	ch.Assert(db.Model(&IMAP{}).Where("user_id = ?", 1).Update("oauth_token_expiry", soon).Error, check.Equals, nil)
	stored, _ = GetIMAP(1)
	token, err = GetValidAccessToken(context.Background(), &stored[0])
	ch.Assert(err, check.Equals, nil)
	ch.Assert(token, check.Equals, "access-2")
	ch.Assert(form.Get("grant_type"), check.Equals, "refresh_token")
	ch.Assert(form.Get("refresh_token"), check.Equals, "refresh-rotated")
	stored, _ = GetIMAP(1)
	token, err = GetValidAccessToken(context.Background(), &stored[0])
	ch.Assert(err, check.Equals, nil)
	ch.Assert(token, check.Equals, "access-2")
	ch.Assert(*requests, check.Equals, 2)

	// Saving the settings again without the secret keeps secret and account.
	again := oauthMailbox()
	again.OAuthClientSecret = ""
	again.Folder = "Reported"
	ch.Assert(PostIMAP(&again, 1), check.Equals, nil)
	stored, _ = GetIMAP(1)
	ch.Assert(stored[0].Folder, check.Equals, "Reported")
	ch.Assert(stored[0].OAuthClientSecret, check.Equals, "client-secret-value")
	ch.Assert(stored[0].OAuthConnected, check.Equals, true)

	// Another mailbox or application has to be connected anew.
	other := oauthMailbox()
	other.Username = "someone-else@example.com"
	ch.Assert(PostIMAP(&other, 1), check.Equals, nil)
	stored, _ = GetIMAP(1)
	ch.Assert(stored[0].OAuthConnected, check.Equals, false)

	ch.Assert(StoreOAuthToken(&stored[0], tok), check.Equals, nil)
	ch.Assert(DisconnectOAuth(1), check.Equals, nil)
	stored, _ = GetIMAP(1)
	ch.Assert(stored[0].OAuthConnected, check.Equals, false)
}

func (s *ModelsSuite) TestIMAPLoginErrorsAreCounted(ch *check.C) {
	im := IMAP{UserId: 1, Enabled: true, Host: "localhost", Port: 993, Username: "imap-user", Password: "imap-secret"}
	ch.Assert(PostIMAP(&im, 1), check.Equals, nil)

	ch.Assert(RecordLoginError(&im, errors.New("IMAP login failed: wrong password")), check.Equals, nil)
	ch.Assert(RecordLoginError(&im, errors.New(strings.Repeat("x", 600))), check.Equals, nil)
	ch.Assert(IncrementNonCampaignEmails(&im, 3), check.Equals, nil)
	got, err := GetIMAP(1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got[0].ConsecutiveLoginErrors, check.Equals, uint32(2))
	ch.Assert(len(got[0].LastLoginError), check.Equals, 250)
	ch.Assert(got[0].NonCampaignEmailsCount, check.Equals, uint32(3))

	ch.Assert(SuccessfulLogin(&im), check.Equals, nil)
	got, _ = GetIMAP(1)
	ch.Assert(got[0].ConsecutiveLoginErrors, check.Equals, uint32(0))
	ch.Assert(got[0].LastLoginError, check.Equals, "")
	ch.Assert(got[0].LastLogin.IsZero(), check.Equals, false)

	// Saving new settings starts the count again.
	ch.Assert(RecordLoginError(&im, errors.New("again")), check.Equals, nil)
	ch.Assert(PostIMAP(&im, 1), check.Equals, nil)
	got, _ = GetIMAP(1)
	ch.Assert(got[0].ConsecutiveLoginErrors, check.Equals, uint32(0))
	ch.Assert(got[0].NonCampaignEmailsCount, check.Equals, uint32(3))
}
