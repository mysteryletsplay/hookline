package models

import (
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	log "github.com/hookline/hookline/internal/logger"
	"gorm.io/gorm"
)

// The kinds of objects a tag can be attached to, as stored in
// taggables.taggable_type. They are fixed strings and not derived from Go
// type names, so renaming a struct never detaches existing tags.
const (
	TaggableTemplate = "template"
	TaggablePage     = "page"
	TaggableSMTP     = "smtp"
	TaggableCampaign = "campaign"
	TaggableGroup    = "group"
)

// MaxTagNameLength and MaxTagsPerObject bound what a client can store.
const (
	MaxTagNameLength = 64
	MaxTagsPerObject = 20
)

// Tag is a label of one organization that can be attached to its
// templates, pages, sending profiles, groups and campaigns. Ported from
// Gophish-NG, where a tag belongs to a team.
type Tag struct {
	Id             int64     `json:"id" gorm:"column:id;primaryKey"`
	OrganizationId int64     `json:"-" gorm:"column:organization_id"`
	Name           string    `json:"name"`
	Color          string    `json:"color"`
	ModifiedDate   time.Time `json:"modified_date"`
	// Count is how many objects carry the tag; filled in by GetTags.
	Count int64 `json:"count" gorm:"-"`
}

// taggable links a tag to an object.
type taggable struct {
	TagId        int64  `gorm:"column:tag_id"`
	TaggableType string `gorm:"column:taggable_type"`
	TaggableId   int64  `gorm:"column:taggable_id"`
}

// TableName pins the name of the join table.
func (taggable) TableName() string { return "taggables" }

// ErrTagNameNotSpecified is thrown when a tag name is blank.
var ErrTagNameNotSpecified = errors.New("Tag name not specified")

// ErrTagNameTooLong is thrown when a tag name exceeds MaxTagNameLength.
var ErrTagNameTooLong = errors.New("Tag names can have at most 64 characters")

// ErrTooManyTags is thrown when an object would get more than
// MaxTagsPerObject tags.
var ErrTooManyTags = errors.New("An object can have at most 20 tags")

// ErrInvalidTagColor is thrown when a color is not of the form #rrggbb.
var ErrInvalidTagColor = errors.New("Tag color must be empty or of the form #rrggbb")

var tagColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// normalizeTagNames trims the names, drops empty ones and duplicates
// (ignoring case) and sorts the rest.
func normalizeTagNames(names []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		key := strings.ToLower(n)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	return out
}

// validateTagNames checks a normalized set of names.
func validateTagNames(names []string) error {
	if len(names) > MaxTagsPerObject {
		return ErrTooManyTags
	}
	for _, n := range names {
		if len([]rune(n)) > MaxTagNameLength {
			return ErrTagNameTooLong
		}
	}
	return nil
}

func (t *Tag) validate() error {
	t.Name = strings.TrimSpace(t.Name)
	switch {
	case t.Name == "":
		return ErrTagNameNotSpecified
	case len([]rune(t.Name)) > MaxTagNameLength:
		return ErrTagNameTooLong
	case t.Color != "" && !tagColorPattern.MatchString(t.Color):
		return ErrInvalidTagColor
	}
	return nil
}

// GetTags returns the tags of the organization, ordered by name, each with
// the number of objects that carry it.
func GetTags(oid int64) ([]Tag, error) {
	tags := []Tag{}
	err := db.Where("organization_id=?", oid).Order("name").Find(&tags).Error
	if err != nil {
		log.Error(err)
		return tags, err
	}
	type usage struct {
		TagId int64
		N     int64
	}
	counts := []usage{}
	err = db.Table("taggables").
		Select("taggables.tag_id AS tag_id, COUNT(*) AS n").
		Joins("JOIN tags ON tags.id = taggables.tag_id").
		Where("tags.organization_id=?", oid).
		Group("taggables.tag_id").Scan(&counts).Error
	if err != nil {
		log.Error(err)
		return tags, err
	}
	byID := make(map[int64]int64, len(counts))
	for _, c := range counts {
		byID[c.TagId] = c.N
	}
	for i := range tags {
		tags[i].Count = byID[tags[i].Id]
	}
	return tags, nil
}

// GetTag returns a tag of the organization.
func GetTag(id int64, oid int64) (Tag, error) {
	tag := Tag{}
	err := db.Where("organization_id=? AND id=?", oid, id).First(&tag).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Error(err)
	}
	return tag, err
}

// tagNameTaken reports whether another tag of the organization has the
// name, ignoring case. The unique index alone would let "DE" and "de"
// coexist on SQLite.
func tagNameTaken(name string, oid int64, exceptID int64) (bool, error) {
	var n int64
	err := db.Model(&Tag{}).
		Where("organization_id=? AND LOWER(name)=LOWER(?) AND id<>?", oid, name, exceptID).
		Count(&n).Error
	return n > 0, err
}

// PostTag creates a tag. Tags are usually created by tagging an object;
// creating one directly allows giving it a color first.
func PostTag(t *Tag) error {
	if err := t.validate(); err != nil {
		return err
	}
	taken, err := tagNameTaken(t.Name, t.OrganizationId, 0)
	if err != nil {
		return err
	}
	if taken {
		return ErrNameInUse
	}
	t.Id = 0
	t.ModifiedDate = time.Now().UTC()
	err = nameConflict(db.Create(t).Error)
	if err != nil {
		log.Error(err)
	}
	return err
}

// PutTag renames or recolors a tag of its organization. Every object that
// carries the tag shows the new name.
func PutTag(t *Tag) error {
	if err := t.validate(); err != nil {
		return err
	}
	taken, err := tagNameTaken(t.Name, t.OrganizationId, t.Id)
	if err != nil {
		return err
	}
	if taken {
		return ErrNameInUse
	}
	t.ModifiedDate = time.Now().UTC()
	err = nameConflict(db.Model(&Tag{}).
		Where("id=? AND organization_id=?", t.Id, t.OrganizationId).
		Updates(map[string]interface{}{"name": t.Name, "color": t.Color, "modified_date": t.ModifiedDate}).Error)
	if err != nil {
		log.Error(err)
	}
	return err
}

// DeleteTag removes a tag of the organization and detaches it from every
// object. The objects themselves stay.
func DeleteTag(id int64, oid int64) error {
	tag, err := GetTag(id, oid)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tag_id=?", tag.Id).Delete(&taggable{}).Error; err != nil {
			return err
		}
		return tx.Where("organization_id=? AND id=?", oid, tag.Id).Delete(&Tag{}).Error
	})
}

// getOrCreateTag resolves a tag of the organization by name, ignoring
// case, and creates it when there is none.
func getOrCreateTag(tx *gorm.DB, name string, oid int64) (Tag, error) {
	tag := Tag{}
	err := tx.Where("organization_id=? AND LOWER(name)=LOWER(?)", oid, name).First(&tag).Error
	if err == nil {
		return tag, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return tag, err
	}
	tag = Tag{OrganizationId: oid, Name: name, ModifiedDate: time.Now().UTC()}
	err = tx.Create(&tag).Error
	return tag, err
}

// tagsFor returns the names of the tags on one object, sorted. Only tags
// of the given organization are considered.
func tagsFor(taggableType string, id int64, oid int64) ([]string, error) {
	names := []string{}
	err := db.Model(&Tag{}).
		Joins("JOIN taggables ON taggables.tag_id = tags.id").
		Where("taggables.taggable_type=? AND taggables.taggable_id=? AND tags.organization_id=?", taggableType, id, oid).
		Order("tags.name").
		Pluck("tags.name", &names).Error
	if err != nil {
		log.Error(err)
	}
	return names, err
}

// tagsByObject returns the tag names of every object of one kind in the
// organization, keyed by object id. Lists use it instead of one query per
// row.
func tagsByObject(taggableType string, oid int64) (map[int64][]string, error) {
	type row struct {
		TaggableId int64
		Name       string
	}
	rows := []row{}
	err := db.Table("taggables").
		Select("taggables.taggable_id AS taggable_id, tags.name AS name").
		Joins("JOIN tags ON tags.id = taggables.tag_id").
		Where("taggables.taggable_type=? AND tags.organization_id=?", taggableType, oid).
		Order("tags.name").Scan(&rows).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}
	out := map[int64][]string{}
	for _, r := range rows {
		out[r.TaggableId] = append(out[r.TaggableId], r.Name)
	}
	return out, nil
}

// tagsOrEmpty returns the object's tags from a tagsByObject result, never
// nil, so that JSON shows [] and not null.
func tagsOrEmpty(byID map[int64][]string, id int64) []string {
	if tags := byID[id]; tags != nil {
		return tags
	}
	return []string{}
}

// loadTags fills *dst with the tags of the object. A failure is logged and
// leaves an empty list: tags are decoration and must not make an object
// unreadable.
func loadTags(dst *[]string, taggableType string, id int64, oid int64) {
	names, err := tagsFor(taggableType, id, oid)
	if err != nil || names == nil {
		names = []string{}
	}
	*dst = names
}

// saveTags stores *names as the tags of an object the caller has already
// checked to belong to the organization, and writes the normalized list
// back. A nil list means "not given": the object keeps its tags, which is
// what a client that does not know about tags sends.
func saveTags(names *[]string, taggableType string, id int64, oid int64) error {
	if *names == nil {
		loadTags(names, taggableType, id, oid)
		return nil
	}
	normalized := normalizeTagNames(*names)
	if err := validateTagNames(normalized); err != nil {
		return err
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		want := map[int64]bool{}
		for _, n := range normalized {
			tag, err := getOrCreateTag(tx, n, oid)
			if err != nil {
				return err
			}
			want[tag.Id] = true
		}
		// Only links to tags of this organization are looked at, so a
		// link to a foreign tag could never be touched from here.
		current := []taggable{}
		err := tx.Model(&taggable{}).
			Joins("JOIN tags ON tags.id = taggables.tag_id").
			Where("taggables.taggable_type=? AND taggables.taggable_id=? AND tags.organization_id=?", taggableType, id, oid).
			Select("taggables.*").Find(&current).Error
		if err != nil {
			return err
		}
		have := map[int64]bool{}
		for _, t := range current {
			have[t.TagId] = true
			if !want[t.TagId] {
				err := tx.Where("tag_id=? AND taggable_type=? AND taggable_id=?", t.TagId, taggableType, id).
					Delete(&taggable{}).Error
				if err != nil {
					return err
				}
			}
		}
		for tagID := range want {
			if have[tagID] {
				continue
			}
			link := taggable{TagId: tagID, TaggableType: taggableType, TaggableId: id}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Error(err)
		return err
	}
	loadTags(names, taggableType, id, oid)
	return nil
}

// deleteTagsFor detaches every tag from an object that is being deleted.
// Object ids are unique per kind across organizations, so no organization
// is needed. The tags stay.
func deleteTagsFor(taggableType string, id int64) error {
	err := db.Where("taggable_type=? AND taggable_id=?", taggableType, id).Delete(&taggable{}).Error
	if err != nil {
		log.Error(err)
	}
	return err
}

// deleteOrganizationTags removes the tags of an organization that is
// being deleted, with their links.
func deleteOrganizationTags(oid int64) error {
	return db.Transaction(func(tx *gorm.DB) error {
		ids := []int64{}
		if err := tx.Model(&Tag{}).Where("organization_id=?", oid).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		if err := tx.Where("tag_id IN ?", ids).Delete(&taggable{}).Error; err != nil {
			return err
		}
		return tx.Where("organization_id=?", oid).Delete(&Tag{}).Error
	})
}

// TaggedIDs returns the ids of the objects of one kind in the organization
// that carry at least one of the named tags. No names, no ids.
func TaggedIDs(taggableType string, oid int64, names []string) (map[int64]bool, error) {
	names = normalizeTagNames(names)
	ids := map[int64]bool{}
	if len(names) == 0 {
		return ids, nil
	}
	lower := make([]string, len(names))
	for i, n := range names {
		lower[i] = strings.ToLower(n)
	}
	found := []int64{}
	err := db.Model(&taggable{}).
		Joins("JOIN tags ON tags.id = taggables.tag_id").
		Where("taggables.taggable_type=? AND tags.organization_id=? AND LOWER(tags.name) IN ?", taggableType, oid, lower).
		Distinct().Pluck("taggables.taggable_id", &found).Error
	if err != nil {
		log.Error(err)
		return ids, err
	}
	for _, id := range found {
		ids[id] = true
	}
	return ids, nil
}

// SetCampaignTags replaces the tags of a campaign of the organization. A
// campaign cannot be edited otherwise, so its tags have their own call.
func SetCampaignTags(id int64, oid int64, names []string) ([]string, error) {
	var n int64
	err := db.Model(&Campaign{}).Where("id=? AND organization_id=?", id, oid).Count(&n).Error
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	if names == nil {
		names = []string{}
	}
	err = saveTags(&names, TaggableCampaign, id, oid)
	return names, err
}
