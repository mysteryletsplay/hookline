package models

import (
	"errors"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	log "github.com/hookline/hookline/internal/logger"
)

// Page contains the fields used for a Page model
type Page struct {
	Id                 int64  `json:"id" gorm:"column:id;primaryKey"`
	UserId             int64  `json:"-" gorm:"column:user_id"`
	OrganizationId     int64  `json:"-" gorm:"column:organization_id"`
	Name               string `json:"name"`
	HTML               string `json:"html" gorm:"column:html"`
	CaptureCredentials bool   `json:"capture_credentials" gorm:"column:capture_credentials"`
	CapturePasswords   bool   `json:"capture_passwords" gorm:"column:capture_passwords"`
	RedirectURL        string `json:"redirect_url" gorm:"column:redirect_url"`
	// AwarenessEnabled, when true, makes the phishing server show
	// AwarenessHTML (the "you were phished" reveal) to the target after
	// their terminal interaction with this page — see the awareness module
	// in the phishing controller. It takes precedence over RedirectURL.
	AwarenessEnabled bool      `json:"awareness_enabled" gorm:"column:awareness_enabled"`
	AwarenessHTML    string    `json:"awareness_html" gorm:"column:awareness_html"`
	ModifiedDate     time.Time `json:"modified_date"`
	// Tags are the names of the organization's tags on this object. nil in
	// a request leaves them as they are.
	Tags []string `json:"tags" gorm:"-"`
}

// ErrPageNameNotSpecified is thrown if the name of the landing page is blank.
var ErrPageNameNotSpecified = errors.New("Page Name not specified")

// parseHTML parses the page HTML on save to handle the
// capturing (or lack thereof!) of credentials and passwords
func (p *Page) parseHTML() error {
	d, err := goquery.NewDocumentFromReader(strings.NewReader(p.HTML))
	if err != nil {
		return err
	}
	forms := d.Find("form")
	forms.Each(func(i int, f *goquery.Selection) {
		// We always want the submitted events to be
		// sent to our server
		f.SetAttr("action", "")
		if p.CaptureCredentials {
			// If we don't want to capture passwords,
			// find all the password fields and remove the "name" attribute.
			if !p.CapturePasswords {
				inputs := f.Find("input")
				inputs.Each(func(j int, input *goquery.Selection) {
					if t, _ := input.Attr("type"); strings.EqualFold(t, "password") {
						input.RemoveAttr("name")
					}
				})
			} else {
				// If the user chooses to re-enable the capture passwords setting,
				// we need to re-add the name attribute
				inputs := f.Find("input")
				inputs.Each(func(j int, input *goquery.Selection) {
					if t, _ := input.Attr("type"); strings.EqualFold(t, "password") {
						input.SetAttr("name", "password")
					}
				})
			}
		} else {
			// Otherwise, remove the name from all
			// inputs.
			inputFields := f.Find("input")
			inputFields.Each(func(j int, input *goquery.Selection) {
				input.RemoveAttr("name")
			})
		}
	})
	p.HTML, err = d.Html()
	return err
}

// Validate ensures that a page contains the appropriate details
func (p *Page) Validate() error {
	if err := validateTagNames(normalizeTagNames(p.Tags)); err != nil {
		return err
	}
	if p.Name == "" {
		return ErrPageNameNotSpecified
	}
	// If the user specifies to capture passwords,
	// we automatically capture credentials
	if p.CapturePasswords && !p.CaptureCredentials {
		p.CaptureCredentials = true
	}
	if err := ValidateTemplate(p.HTML); err != nil {
		return err
	}
	if err := ValidateTemplate(p.RedirectURL); err != nil {
		return err
	}
	// The awareness page is rendered through ExecuteTemplate just like the
	// landing page, so it must be a valid template too.
	if err := ValidateTemplate(p.AwarenessHTML); err != nil {
		return err
	}
	return p.parseHTML()
}

// GetPages returns the pages owned by the given user.
func GetPages(oid int64) ([]Page, error) {
	ps := []Page{}
	err := db.Where("organization_id=?", oid).Find(&ps).Error
	if err != nil {
		log.Error(err)
		return ps, err
	}
	tags, _ := tagsByObject(TaggablePage, oid)
	for i := range ps {
		ps[i].Tags = tagsOrEmpty(tags, ps[i].Id)
	}
	return ps, err
}

// GetPage returns the page, if it exists, specified by the given id and user_id.
func GetPage(id int64, oid int64) (Page, error) {
	p := Page{}
	err := db.Where("organization_id=? and id=?", oid, id).First(&p).Error
	if err != nil {
		log.Error(err)
		return p, err
	}
	loadTags(&p.Tags, TaggablePage, p.Id, oid)
	return p, err
}

// GetPageByID returns the page with the given id regardless of which
// organization owns it. It is meant for the phishing server, which resolves
// the page from a campaign or test email it has already looked up; API
// handlers must use GetPage so a caller only reaches their own organization.
func GetPageByID(id int64) (Page, error) {
	p := Page{}
	err := db.Where("id=?", id).First(&p).Error
	if err != nil {
		log.Error(err)
	}
	return p, err
}

// GetPageByName returns the page, if it exists, specified by the given name and user_id.
func GetPageByName(n string, oid int64) (Page, error) {
	p := Page{}
	err := db.Where("organization_id=? and name=?", oid, n).First(&p).Error
	if err != nil {
		log.Error(err)
	}
	return p, err
}

// PostPage creates a new page in the database.
func PostPage(p *Page) error {
	err := p.Validate()
	if err != nil {
		log.Error(err)
		return err
	}
	if err = resolveOrganization(&p.OrganizationId, p.UserId); err != nil {
		return err
	}
	// Insert into the DB
	err = nameConflict(db.Save(p).Error)
	if err != nil {
		log.Error(err)
		return err
	}
	return saveTags(&p.Tags, TaggablePage, p.Id, p.OrganizationId)
}

// PutPage edits an existing Page in the database.
// Per the PUT Method RFC, it presumes all data for a page is provided.
func PutPage(p *Page) error {
	err := p.Validate()
	if err != nil {
		return err
	}
	if err = resolveOrganization(&p.OrganizationId, p.UserId); err != nil {
		return err
	}
	err = nameConflict(db.Where("id=?", p.Id).Save(p).Error)
	if err != nil {
		log.Error(err)
		return err
	}
	return saveTags(&p.Tags, TaggablePage, p.Id, p.OrganizationId)
}

// DeletePage deletes an existing page in the database.
// An error is returned if a page with the given user id and page id is not found.
func DeletePage(id int64, oid int64) error {
	err := db.Where("organization_id=?", oid).Delete(Page{Id: id}).Error
	if err != nil {
		log.Error(err)
		return err
	}
	return deleteTagsFor(TaggablePage, id)
}
