-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- NIST Phish Scale rating of a campaign: how hard its email is to detect
-- for the people it is sent to. Ported from Gophish-NG; the rating belongs
-- to the campaign's organization.
--
-- It describes the email and the audience, not a recipient, so it holds no
-- personal data and stays when a campaign is anonymized.
CREATE TABLE phish_scale (
    id                INTEGER PRIMARY KEY AUTO_INCREMENT,
    campaign_id       INTEGER NOT NULL UNIQUE,
    organization_id   INTEGER NOT NULL,
    premise_alignment VARCHAR(16) NOT NULL DEFAULT '',
    notes             TEXT,
    modified_date     DATETIME
);
CREATE INDEX idx_phish_scale_organization ON phish_scale (organization_id);

CREATE TABLE phish_scale_cues (
    id             INTEGER PRIMARY KEY AUTO_INCREMENT,
    phish_scale_id INTEGER NOT NULL,
    cue_key        VARCHAR(64) NOT NULL,
    `count`        INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_phish_scale_cues_phish_scale_id ON phish_scale_cues (phish_scale_id);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE phish_scale_cues;
DROP TABLE phish_scale;
