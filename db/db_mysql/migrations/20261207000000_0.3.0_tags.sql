-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- Tags per organization. Ported from Gophish-NG, where they belong to a
-- team. A tag can be attached to templates, pages, sending profiles,
-- groups and campaigns of its organization; one tag row serves all of
-- them.
--
-- The link is polymorphic (taggable_type + taggable_id), so another kind
-- of object can be tagged later without a schema change.
CREATE TABLE tags (
    id              INTEGER PRIMARY KEY AUTO_INCREMENT,
    organization_id INTEGER NOT NULL,
    name            VARCHAR(64) NOT NULL,
    color           VARCHAR(7) NOT NULL DEFAULT '',
    modified_date   DATETIME
);
CREATE UNIQUE INDEX idx_tags_organization_name ON tags(organization_id, name);

CREATE TABLE taggables (
    tag_id        INTEGER NOT NULL,
    taggable_type VARCHAR(32) NOT NULL,
    taggable_id   INTEGER NOT NULL
);
CREATE UNIQUE INDEX idx_taggables_unique ON taggables(tag_id, taggable_type, taggable_id);
CREATE INDEX idx_taggables_lookup ON taggables(taggable_type, taggable_id);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE taggables;
DROP TABLE tags;
