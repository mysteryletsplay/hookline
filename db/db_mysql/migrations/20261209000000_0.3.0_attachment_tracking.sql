-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- Attachment open tracking: a picture in an attached file that links to
-- the phishing server's /track/attachment address. attachment_opened is
-- set once the picture was loaded for a recipient, independent of the
-- click funnel (like reported). Existing results start as not opened.
ALTER TABLE `results` ADD COLUMN attachment_opened BOOLEAN NOT NULL DEFAULT 0;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
ALTER TABLE `results` DROP COLUMN attachment_opened;
