package models

import (
	"strings"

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
