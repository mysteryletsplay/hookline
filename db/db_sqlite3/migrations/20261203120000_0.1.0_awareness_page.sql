
-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied

-- The awareness module: when awareness_enabled is set on a landing page,
-- the phishing server shows awareness_html (the "you were phished" reveal,
-- with per-template red-flag explanations) to the target after their
-- terminal interaction, instead of the normal redirect.
ALTER TABLE "pages" ADD COLUMN "awareness_enabled" boolean DEFAULT 0;
ALTER TABLE "pages" ADD COLUMN "awareness_html" text;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
