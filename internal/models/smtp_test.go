package models

import (
	"fmt"
	"strings"

	"github.com/hookline/hookline/internal/crypto"
	"gorm.io/gorm"

	check "gopkg.in/check.v1"
)

func (s *ModelsSuite) TestPostSMTP(c *check.C) {
	smtp := SMTP{
		Name:        "Test SMTP",
		Host:        "1.1.1.1:25",
		FromAddress: "foo@example.com",
		UserId:      1,
	}
	err := PostSMTP(&smtp)
	c.Assert(err, check.Equals, nil)
	ss, err := GetSMTPs(1)
	c.Assert(err, check.Equals, nil)
	c.Assert(len(ss), check.Equals, 1)
}

func (s *ModelsSuite) TestPostSMTPNoHost(c *check.C) {
	smtp := SMTP{
		Name:        "Test SMTP",
		FromAddress: "foo@example.com",
		UserId:      1,
	}
	err := PostSMTP(&smtp)
	c.Assert(err, check.Equals, ErrHostNotSpecified)
}

func (s *ModelsSuite) TestPostSMTPNoFrom(c *check.C) {
	smtp := SMTP{
		Name:   "Test SMTP",
		UserId: 1,
		Host:   "1.1.1.1:25",
	}
	err := PostSMTP(&smtp)
	c.Assert(err, check.Equals, ErrFromAddressNotSpecified)
}

func (s *ModelsSuite) TestPostInvalidFrom(c *check.C) {
	smtp := SMTP{
		Name:        "Test SMTP",
		Host:        "1.1.1.1:25",
		FromAddress: "Foo Bar <foo@example.com>",
		UserId:      1,
	}
	err := PostSMTP(&smtp)
	c.Assert(err, check.Equals, ErrInvalidFromAddress)
}

func (s *ModelsSuite) TestPostInvalidFromEmail(c *check.C) {
	smtp := SMTP{
		Name:        "Test SMTP",
		Host:        "1.1.1.1:25",
		FromAddress: "example.com",
		UserId:      1,
	}
	err := PostSMTP(&smtp)
	c.Assert(err, check.Equals, ErrInvalidFromAddress)
}

func (s *ModelsSuite) TestPostSMTPValidHeader(c *check.C) {
	smtp := SMTP{
		Name:        "Test SMTP",
		Host:        "1.1.1.1:25",
		FromAddress: "foo@example.com",
		UserId:      1,
		Headers: []Header{
			Header{Key: "Reply-To", Value: "test@example.com"},
			Header{Key: "X-Mailer", Value: "gophish"},
		},
	}
	err := PostSMTP(&smtp)
	c.Assert(err, check.Equals, nil)
	ss, err := GetSMTPs(1)
	c.Assert(err, check.Equals, nil)
	c.Assert(len(ss), check.Equals, 1)
}

func (s *ModelsSuite) TestSMTPGetDialer(ch *check.C) {
	host := "localhost"
	port := 25
	smtp := SMTP{
		Host:             fmt.Sprintf("%s:%d", host, port),
		IgnoreCertErrors: false,
	}
	d, err := smtp.GetDialer()
	ch.Assert(err, check.Equals, nil)

	dialer := d.(*Dialer).Dialer
	ch.Assert(dialer.Host, check.Equals, host)
	ch.Assert(dialer.Port, check.Equals, port)
	ch.Assert(dialer.TLSConfig.ServerName, check.Equals, host)
	ch.Assert(dialer.TLSConfig.InsecureSkipVerify, check.Equals, smtp.IgnoreCertErrors)
}

func (s *ModelsSuite) TestGetInvalidSMTP(ch *check.C) {
	_, err := GetSMTP(-1, 1)
	ch.Assert(err, check.Equals, gorm.ErrRecordNotFound)
}

func (s *ModelsSuite) TestSMTPCredentialsEncryptedAtRest(ch *check.C) {
	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()

	smtp := SMTP{
		Name:        "Encrypted SMTP",
		Host:        "1.1.1.1:25",
		FromAddress: "foo@example.com",
		UserId:      1,
		Username:    "smtp-user",
		Password:    "super-secret-password",
	}
	err = PostSMTP(&smtp)
	ch.Assert(err, check.Equals, nil)

	// The caller's struct must be left holding the plaintext it was given
	// (not the ciphertext that was written to the DB), since this struct is
	// what the API handler echoes back in the JSON response.
	ch.Assert(smtp.Username, check.Equals, "smtp-user")
	ch.Assert(smtp.Password, check.Equals, "super-secret-password")

	// The raw row in the database must hold ciphertext, not plaintext.
	var rawPassword, rawUsername string
	row := db.Table("smtp").Where("id = ?", smtp.Id).Select("username, password").Row()
	err = row.Scan(&rawUsername, &rawPassword)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(strings.HasPrefix(rawPassword, crypto.Prefix), check.Equals, true)
	ch.Assert(strings.HasPrefix(rawUsername, crypto.Prefix), check.Equals, true)
	ch.Assert(rawPassword, check.Not(check.Equals), "super-secret-password")

	// Reading it back through the model layer must transparently decrypt it.
	got, err := GetSMTP(smtp.Id, 1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Username, check.Equals, "smtp-user")
	ch.Assert(got.Password, check.Equals, "super-secret-password")

	// PutSMTP (edit) must behave the same way.
	got.Password = "a-different-secret"
	err = PutSMTP(&got)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Password, check.Equals, "a-different-secret")

	row = db.Table("smtp").Where("id = ?", smtp.Id).Select("password").Row()
	err = row.Scan(&rawPassword)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(strings.HasPrefix(rawPassword, crypto.Prefix), check.Equals, true)

	got2, err := GetSMTP(smtp.Id, 1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got2.Password, check.Equals, "a-different-secret")
}

func (s *ModelsSuite) TestSMTPCredentialsPlaintextWithoutKey(ch *check.C) {
	smtp := SMTP{
		Name:        "Plaintext SMTP",
		Host:        "1.1.1.1:25",
		FromAddress: "foo@example.com",
		UserId:      1,
		Username:    "smtp-user",
		Password:    "plain-password",
	}
	err := PostSMTP(&smtp)
	ch.Assert(err, check.Equals, nil)

	var rawPassword string
	row := db.Table("smtp").Where("id = ?", smtp.Id).Select("password").Row()
	err = row.Scan(&rawPassword)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(rawPassword, check.Equals, "plain-password")

	got, err := GetSMTP(smtp.Id, 1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Password, check.Equals, "plain-password")
}

func (s *ModelsSuite) TestDefaultDeniedDial(ch *check.C) {
	host := "169.254.169.254"
	port := 25
	smtp := SMTP{
		Host: fmt.Sprintf("%s:%d", host, port),
	}
	d, err := smtp.GetDialer()
	ch.Assert(err, check.Equals, nil)
	_, err = d.Dial()
	ch.Assert(err, check.ErrorMatches, ".*upstream connection denied.*")
}

func (s *ModelsSuite) TestSMTPSendRateAndCC(c *check.C) {
	smtp := SMTP{Name: "Rate limited", Host: "1.1.1.1:25", FromAddress: "foo@example.com", UserId: 1}
	smtp.SendRate = -1
	c.Assert(PostSMTP(&smtp), check.Equals, ErrInvalidSendRate)
	smtp.SendRate = 5
	smtp.CC = "audit@example.com, not-an-address"
	c.Assert(PostSMTP(&smtp), check.Equals, ErrInvalidCCAddress)
	smtp.CC = " audit@example.com ,, Security Team <security@example.com> "
	c.Assert(PostSMTP(&smtp), check.Equals, nil)

	got, err := GetSMTP(smtp.Id, smtp.OrganizationId)
	c.Assert(err, check.Equals, nil)
	c.Assert(got.SendRate, check.Equals, 5)
	c.Assert(got.CCAddresses(), check.DeepEquals, []string{"audit@example.com", "Security Team <security@example.com>"})

	// A profile saved before the columns existed has neither.
	plain := SMTP{Name: "Plain", Host: "1.1.1.1:25", FromAddress: "foo@example.com", UserId: 1}
	c.Assert(PostSMTP(&plain), check.Equals, nil)
	got, err = GetSMTP(plain.Id, plain.OrganizationId)
	c.Assert(err, check.Equals, nil)
	c.Assert(got.SendRate, check.Equals, 0)
	c.Assert(len(got.CCAddresses()), check.Equals, 0)
}
