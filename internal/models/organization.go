package models

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
)

// DefaultOrganizationSlug is the slug of the organization that pre-existing
// (or single-tenant) users are backfilled into by the multi-tenant
// migration, and that the bootstrap super admin is assigned to on a fresh
// install.
const DefaultOrganizationSlug = "default"

// ErrOrganizationNameEmpty is thrown when an organization is saved without a name.
var ErrOrganizationNameEmpty = errors.New("Organization name cannot be empty")

// ErrOrganizationSlugTaken is thrown when an organization's slug collides with an existing one.
var ErrOrganizationSlugTaken = errors.New("Organization slug already in use")

// ErrOrganizationNotEmpty is thrown when attempting to delete an organization that still has users.
var ErrOrganizationNotEmpty = errors.New("Cannot delete an organization that still has users; move or delete its users first")

// ErrDefaultOrganizationSlug is thrown when attempting to change the slug
// of the default organization.
var ErrDefaultOrganizationSlug = errors.New("The slug of the default organization cannot be changed")

// ErrOrganizationIsDefault is thrown when attempting to delete the default organization.
var ErrOrganizationIsDefault = errors.New("Cannot delete the default organization")

var slugInvalidChars = regexp.MustCompile(`[^a-z0-9-]+`)
var slugRepeatedHyphens = regexp.MustCompile(`-+`)

// Organization represents a tenant within HookLine. Every User belongs to
// exactly one Organization. Campaigns, Groups, Templates, Pages and Sending
// Profiles are owned by the Organization itself and shared by its users.
type Organization struct {
	Id           int64     `json:"id"`
	Name         string    `json:"name" gorm:"not null"`
	Slug         string    `json:"slug" gorm:"not null;unique"`
	CreatedDate  time.Time `json:"created_date"`
	ModifiedDate time.Time `json:"modified_date"`
	// RequireFIDO2 makes a security key part of every login of the
	// organization's users: who has none registers one at the next login.
	RequireFIDO2 bool `json:"require_fido2" gorm:"column:require_fido2"`
	// APIKeysDisabled refuses the API keys of the organization's users.
	// The web interface keeps working: it signs in with a session.
	APIKeysDisabled bool `json:"api_keys_disabled" gorm:"column:api_keys_disabled"`
}

// TableName specifies the database table name for gorm.
func (o *Organization) TableName() string {
	return "organizations"
}

// Slugify converts a name into a URL/identifier-safe slug: lowercase,
// non-alphanumeric runs collapsed to a single hyphen, trimmed of leading
// and trailing hyphens.
func Slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = slugInvalidChars.ReplaceAllString(s, "-")
	s = slugRepeatedHyphens.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// GetOrganizations returns every organization known to HookLine. Callers
// are responsible for verifying the requesting user holds
// PermissionManageOrganizations before exposing this system-wide list.
func GetOrganizations() ([]Organization, error) {
	os := []Organization{}
	err := db.Order("name asc").Find(&os).Error
	return os, err
}

// GetOrganization returns the organization with the given id.
func GetOrganization(id int64) (Organization, error) {
	o := Organization{}
	err := db.Where("id=?", id).First(&o).Error
	return o, err
}

// GetOrganizationBySlug returns the organization with the given slug.
func GetOrganizationBySlug(slug string) (Organization, error) {
	o := Organization{}
	err := db.Where("slug=?", slug).First(&o).Error
	return o, err
}

// GetDefaultOrganization returns the organization that pre-existing users
// are backfilled into. It is created by the multi-tenant database migration
// and should always exist; this is a thin lookup helper for Go code (e.g.
// the bootstrap admin creation path) that needs its id.
func GetDefaultOrganization() (Organization, error) {
	return GetOrganizationBySlug(DefaultOrganizationSlug)
}

// PostOrganization creates a new organization. If Slug is empty, it is
// derived from Name. CreatedDate/ModifiedDate are set to now.
func PostOrganization(o *Organization) error {
	if strings.TrimSpace(o.Name) == "" {
		return ErrOrganizationNameEmpty
	}
	if o.Slug == "" {
		o.Slug = Slugify(o.Name)
	} else {
		o.Slug = Slugify(o.Slug)
	}
	if _, err := GetOrganizationBySlug(o.Slug); err == nil {
		return ErrOrganizationSlugTaken
	}
	// Always insert. A caller-supplied id would turn the Save below into an
	// overwrite of an existing organization.
	o.Id = 0
	o.CreatedDate = time.Now().UTC()
	o.ModifiedDate = o.CreatedDate
	return db.Save(o).Error
}

// PutOrganization updates an existing organization's Name (and, if changed,
// re-slugifies Slug, rejecting a collision with a different organization).
func PutOrganization(o *Organization) error {
	if strings.TrimSpace(o.Name) == "" {
		return ErrOrganizationNameEmpty
	}
	o.Slug = Slugify(o.Slug)
	// Startup looks the default organization up by its slug, so that slug
	// is fixed. Its display name can still be changed.
	stored, err := GetOrganization(o.Id)
	if err != nil {
		return err
	}
	if stored.Slug == DefaultOrganizationSlug && o.Slug != DefaultOrganizationSlug {
		return ErrDefaultOrganizationSlug
	}
	if existing, err := GetOrganizationBySlug(o.Slug); err == nil && existing.Id != o.Id {
		return ErrOrganizationSlugTaken
	}
	o.ModifiedDate = time.Now().UTC()
	return db.Save(o).Error
}

// SetOrganizationSecurity stores the login policy of an organization.
func SetOrganizationSecurity(id int64, requireFIDO2, apiKeysDisabled bool) (Organization, error) {
	o, err := GetOrganization(id)
	if err != nil {
		return o, err
	}
	o.RequireFIDO2 = requireFIDO2
	o.APIKeysDisabled = apiKeysDisabled
	o.ModifiedDate = time.Now().UTC()
	err = db.Model(&Organization{}).Where("id=?", id).Updates(map[string]interface{}{
		"require_fido2": requireFIDO2, "api_keys_disabled": apiKeysDisabled, "modified_date": o.ModifiedDate}).Error
	return o, err
}

// DeleteOrganization removes an organization together with everything it
// owns: its campaigns (and their results), recipient groups, templates,
// landing pages and sending profiles. It refuses to delete the default
// organization or any organization that still has users assigned to it —
// callers must move or delete those users first.
func DeleteOrganization(id int64) error {
	org, err := GetOrganization(id)
	if err != nil {
		return err
	}
	if org.Slug == DefaultOrganizationSlug {
		return ErrOrganizationIsDefault
	}
	var userCount int64
	if err := db.Model(&User{}).Where("organization_id=?", id).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount > 0 {
		return ErrOrganizationNotEmpty
	}
	if err := deleteOrganizationData(id); err != nil {
		return err
	}
	return db.Where("id=?", id).Delete(&Organization{}).Error
}

// deleteOrganizationData deletes every object owned by the organization.
func deleteOrganizationData(oid int64) error {
	campaigns, err := GetCampaigns(oid)
	if err != nil {
		return err
	}
	for _, c := range campaigns {
		if err = DeleteCampaign(c.Id); err != nil {
			return err
		}
	}
	pages, err := GetPages(oid)
	if err != nil {
		return err
	}
	for _, p := range pages {
		if err = DeletePage(p.Id, oid); err != nil {
			return err
		}
	}
	templates, err := GetTemplates(oid)
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	for _, t := range templates {
		if err = DeleteTemplate(t.Id, oid); err != nil {
			return err
		}
	}
	groups, err := GetGroups(oid)
	if err != nil {
		return err
	}
	for i := range groups {
		if err = DeleteGroup(&groups[i]); err != nil {
			return err
		}
	}
	profiles, err := GetSMTPs(oid)
	if err != nil {
		return err
	}
	for _, sp := range profiles {
		if err = DeleteSMTP(sp.Id, oid); err != nil {
			return err
		}
	}
	return deleteOrganizationTags(oid)
}
