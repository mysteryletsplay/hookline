-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- Anonymous campaigns and automatic completion. Ported from Gophish-NG.
--
--   scrub_on_complete        - remove the personal data of the campaign's
--                              results and events when it is completed.
--   scrubbed_date            - when that happened; NULL for a campaign that
--                              still holds personal data.
--   auto_complete_after_days - when > 0, the worker completes the campaign
--                              this many days after its send-by date (or its
--                              launch date when it has none). 0 keeps the
--                              manual-only behaviour.
--
-- Existing campaigns keep their data: both options default to off.
ALTER TABLE `campaigns` ADD COLUMN `scrub_on_complete` BOOLEAN NOT NULL DEFAULT 0;
ALTER TABLE `campaigns` ADD COLUMN `scrubbed_date` DATETIME NULL;
ALTER TABLE `campaigns` ADD COLUMN `auto_complete_after_days` INTEGER NOT NULL DEFAULT 0;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
--
-- Data that was already anonymized stays anonymized; only the marker goes.
ALTER TABLE `campaigns` DROP COLUMN `auto_complete_after_days`;
ALTER TABLE `campaigns` DROP COLUMN `scrubbed_date`;
ALTER TABLE `campaigns` DROP COLUMN `scrub_on_complete`;
