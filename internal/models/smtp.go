package models

import (
	"crypto/tls"
	"errors"
	"net/mail"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gophish/gomail"
	"github.com/hookline/hookline/internal/crypto"
	"github.com/hookline/hookline/internal/dialer"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/mailer"
	"gorm.io/gorm"
)

// Dialer is a wrapper around a standard gomail.Dialer in order
// to implement the mailer.Dialer interface. This allows us to better
// separate the mailer package as opposed to forcing a connection
// between mailer and gomail.
type Dialer struct {
	*gomail.Dialer
}

// Dial wraps the gomail dialer's Dial command
func (d *Dialer) Dial() (mailer.Sender, error) {
	return d.Dialer.Dial()
}

// SMTP contains the attributes needed to handle the sending of campaign emails
type SMTP struct {
	Id               int64     `json:"id" gorm:"column:id;primaryKey"`
	UserId           int64     `json:"-" gorm:"column:user_id"`
	OrganizationId   int64     `json:"-" gorm:"column:organization_id"`
	Interface        string    `json:"interface_type" gorm:"column:interface_type"`
	Name             string    `json:"name"`
	Host             string    `json:"host"`
	Username         string    `json:"username,omitempty"`
	Password         string    `json:"password,omitempty"`
	FromAddress      string    `json:"from_address"`
	IgnoreCertErrors bool      `json:"ignore_cert_errors"`
	Headers          []Header  `json:"headers" gorm:"-"`
	ModifiedDate     time.Time `json:"modified_date"`
	// SendRate is the most emails per second a campaign sends through this
	// profile. 0 means no limit.
	SendRate int `json:"send_rate"`
	// CC is a comma-separated list of addresses that receive a copy of
	// every email sent through this profile. Empty means none.
	CC string `json:"cc"`
	// Tags are the names of the organization's tags on this object. nil in
	// a request leaves them as they are.
	Tags []string `json:"tags" gorm:"-"`
}

// ErrInvalidSendRate indicates that a negative send rate was provided
var ErrInvalidSendRate = errors.New("The send rate cannot be negative")

// ErrInvalidCCAddress is thrown when the CC field holds something that is
// not an email address
var ErrInvalidCCAddress = errors.New("Invalid CC address: not an email address")

// CCAddresses splits the comma-separated CC field into its trimmed
// addresses, skipping empty entries.
func (s *SMTP) CCAddresses() []string {
	addrs := []string{}
	for _, addr := range strings.Split(s.CC, ",") {
		if addr = strings.TrimSpace(addr); addr != "" {
			addrs = append(addrs, addr)
		}
	}
	return addrs
}

// Header contains the fields and methods for a sending profile to have
// custom headers
type Header struct {
	Id     int64  `json:"-"`
	SMTPId int64  `json:"-"`
	Key    string `json:"key"`
	Value  string `json:"value"`
}

// ErrFromAddressNotSpecified is thrown when there is no "From" address
// specified in the SMTP configuration
var ErrFromAddressNotSpecified = errors.New("No From Address specified")

// ErrInvalidFromAddress is thrown when the SMTP From field in the sending
// profiles containes a value that is not an email address
var ErrInvalidFromAddress = errors.New("Invalid SMTP From address because it is not an email address")

// ErrHostNotSpecified is thrown when there is no Host specified
// in the SMTP configuration
var ErrHostNotSpecified = errors.New("No SMTP Host specified")

// ErrInvalidHost indicates that the SMTP server string is invalid
var ErrInvalidHost = errors.New("Invalid SMTP server address")

// TableName specifies the database tablename for Gorm to use
func (s SMTP) TableName() string {
	return "smtp"
}

// Validate ensures that SMTP configs/connections are valid
func (s *SMTP) Validate() error {
	if err := validateTagNames(normalizeTagNames(s.Tags)); err != nil {
		return err
	}
	switch {
	case s.FromAddress == "":
		return ErrFromAddressNotSpecified
	case s.Host == "":
		return ErrHostNotSpecified
	case !validateFromAddress(s.FromAddress):
		return ErrInvalidFromAddress
	case s.SendRate < 0:
		return ErrInvalidSendRate
	}
	for _, cc := range s.CCAddresses() {
		if _, err := mail.ParseAddress(cc); err != nil {
			return ErrInvalidCCAddress
		}
	}
	_, err := mail.ParseAddress(s.FromAddress)
	if err != nil {
		return err
	}
	// Make sure addr is in host:port format
	hp := strings.Split(s.Host, ":")
	if len(hp) > 2 {
		return ErrInvalidHost
	} else if len(hp) < 2 {
		hp = append(hp, "25")
	}
	_, err = strconv.Atoi(hp[1])
	if err != nil {
		return ErrInvalidHost
	}
	return err
}

// decrypt replaces encrypted Username/Password values with their plaintext,
// in place. It's a no-op for values that were never encrypted, so it's safe
// to call on rows written before encryption was enabled.
func (s *SMTP) decrypt() error {
	username, err := crypto.Decrypt(s.Username)
	if err != nil {
		return err
	}
	password, err := crypto.Decrypt(s.Password)
	if err != nil {
		return err
	}
	s.Username, s.Password = username, password
	return nil
}

// BeforeSave, AfterSave and AfterFind are GORM callbacks. Together they
// guarantee that Username/Password are ciphertext in the database and
// plaintext in memory on every path that touches an SMTP row, including
// ones that don't go through the helpers in this file (a campaign loading
// its sending profile, an association save, a future query).
func (s *SMTP) BeforeSave(tx *gorm.DB) error {
	encUsername, err := crypto.Encrypt(s.Username)
	if err != nil {
		return err
	}
	encPassword, err := crypto.Encrypt(s.Password)
	if err != nil {
		return err
	}
	s.Username, s.Password = encUsername, encPassword
	return nil
}

// AfterSave restores the plaintext values after the row is written.
func (s *SMTP) AfterSave(tx *gorm.DB) error {
	return s.decrypt()
}

// AfterFind decrypts the credentials of every SMTP row GORM loads.
func (s *SMTP) AfterFind(tx *gorm.DB) error {
	return s.decrypt()
}

// saveEncrypted encrypts Username/Password, persists s with fn, then
// restores the plaintext values on s so the caller's struct (which is
// frequently echoed back in an API response) isn't left holding ciphertext.
func (s *SMTP) saveEncrypted(fn func(*SMTP) error) error {
	plainUsername, plainPassword := s.Username, s.Password
	encUsername, err := crypto.Encrypt(plainUsername)
	if err != nil {
		return err
	}
	encPassword, err := crypto.Encrypt(plainPassword)
	if err != nil {
		return err
	}
	s.Username, s.Password = encUsername, encPassword
	err = fn(s)
	s.Username, s.Password = plainUsername, plainPassword
	return err
}

// validateFromAddress validates
func validateFromAddress(email string) bool {
	r, _ := regexp.Compile(`^([a-zA-Z0-9_\-\.]+)@([a-zA-Z0-9_\-\.]+)\.([a-zA-Z]{2,18})$`)
	return r.MatchString(email)
}

// GetDialer returns a dialer for the given SMTP profile
func (s *SMTP) GetDialer() (mailer.Dialer, error) {
	// Setup the message and dial
	hp := strings.Split(s.Host, ":")
	if len(hp) < 2 {
		hp = append(hp, "25")
	}
	host := hp[0]
	// Any issues should have been caught in validation, but we'll
	// double check here.
	port, err := strconv.Atoi(hp[1])
	if err != nil {
		log.Error(err)
		return nil, err
	}
	dialer := dialer.Dialer()
	d := gomail.NewWithDialer(dialer, host, port, s.Username, s.Password)
	d.TLSConfig = &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: s.IgnoreCertErrors,
	}
	hostname, err := os.Hostname()
	if err != nil {
		log.Error(err)
		hostname = "localhost"
	}
	d.LocalName = hostname
	return &Dialer{d}, err
}

// GetSMTPs returns the SMTPs owned by the given user.
func GetSMTPs(oid int64) ([]SMTP, error) {
	ss := []SMTP{}
	err := db.Where("organization_id=?", oid).Find(&ss).Error
	if err != nil {
		log.Error(err)
		return ss, err
	}
	for i := range ss {
		err = db.Where("smtp_id=?", ss[i].Id).Find(&ss[i].Headers).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			log.Error(err)
			return ss, err
		}
		if err := ss[i].decrypt(); err != nil {
			log.Error(err)
			return ss, err
		}
	}
	tags, _ := tagsByObject(TaggableSMTP, oid)
	for i := range ss {
		ss[i].Tags = tagsOrEmpty(tags, ss[i].Id)
	}
	return ss, nil
}

// GetSMTP returns the SMTP, if it exists, specified by the given id and user_id.
func GetSMTP(id int64, oid int64) (SMTP, error) {
	s := SMTP{}
	err := db.Where("organization_id=? and id=?", oid, id).First(&s).Error
	if err != nil {
		log.Error(err)
		return s, err
	}
	loadTags(&s.Tags, TaggableSMTP, s.Id, oid)
	err = db.Where("smtp_id=?", s.Id).Find(&s.Headers).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		log.Error(err)
		return s, err
	}
	if err := s.decrypt(); err != nil {
		log.Error(err)
		return s, err
	}
	return s, err
}

// GetSMTPByName returns the SMTP, if it exists, specified by the given name and user_id.
func GetSMTPByName(n string, oid int64) (SMTP, error) {
	s := SMTP{}
	err := db.Where("organization_id=? and name=?", oid, n).First(&s).Error
	if err != nil {
		log.Error(err)
		return s, err
	}
	err = db.Where("smtp_id=?", s.Id).Find(&s.Headers).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		log.Error(err)
	}
	if err := s.decrypt(); err != nil {
		log.Error(err)
		return s, err
	}
	return s, err
}

// PostSMTP creates a new SMTP in the database.
func PostSMTP(s *SMTP) error {
	err := s.Validate()
	if err != nil {
		log.Error(err)
		return err
	}
	if err = resolveOrganization(&s.OrganizationId, s.UserId); err != nil {
		return err
	}
	// Insert into the DB
	err = s.saveEncrypted(func(s *SMTP) error { return nameConflict(db.Save(s).Error) })
	if err != nil {
		log.Error(err)
		return err
	}
	// Save custom headers
	for i := range s.Headers {
		s.Headers[i].SMTPId = s.Id
		err := db.Save(&s.Headers[i]).Error
		if err != nil {
			log.Error(err)
			return err
		}
	}
	return saveTags(&s.Tags, TaggableSMTP, s.Id, s.OrganizationId)
}

// PutSMTP edits an existing SMTP in the database.
// Per the PUT Method RFC, it presumes all data for a SMTP is provided.
func PutSMTP(s *SMTP) error {
	err := s.Validate()
	if err != nil {
		log.Error(err)
		return err
	}
	if err = resolveOrganization(&s.OrganizationId, s.UserId); err != nil {
		return err
	}
	err = s.saveEncrypted(func(s *SMTP) error { return nameConflict(db.Where("id=?", s.Id).Save(s).Error) })
	if err != nil {
		log.Error(err)
		return err
	}
	// Delete all custom headers, and replace with new ones
	err = db.Where("smtp_id=?", s.Id).Delete(&Header{}).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		log.Error(err)
		return err
	}
	// Save custom headers
	for i := range s.Headers {
		s.Headers[i].SMTPId = s.Id
		err := db.Save(&s.Headers[i]).Error
		if err != nil {
			log.Error(err)
			return err
		}
	}
	return saveTags(&s.Tags, TaggableSMTP, s.Id, s.OrganizationId)
}

// DeleteSMTP deletes an existing SMTP in the database.
// An error is returned if a SMTP with the given user id and SMTP id is not found.
func DeleteSMTP(id int64, oid int64) error {
	// Delete all custom headers
	err := db.Where("smtp_id=?", id).Delete(&Header{}).Error
	if err != nil {
		log.Error(err)
		return err
	}
	err = db.Where("organization_id=?", oid).Delete(SMTP{Id: id}).Error
	if err != nil {
		log.Error(err)
		return err
	}
	return deleteTagsFor(TaggableSMTP, id)
}
