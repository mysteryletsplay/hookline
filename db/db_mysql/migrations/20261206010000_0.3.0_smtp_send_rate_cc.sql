-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- Per sending profile: a send rate limit and CC recipients. Ported from
-- Gophish-NG.
--
--   send_rate - the most emails per second a campaign sends through this
--               profile; 0 means no limit, which is the previous behaviour.
--   cc        - comma-separated addresses that receive a copy of every
--               email sent through this profile.
ALTER TABLE `smtp` ADD COLUMN `send_rate` INTEGER NOT NULL DEFAULT 0;
-- MySQL does not allow a default on a TEXT column.
ALTER TABLE `smtp` ADD COLUMN `cc` TEXT NULL;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
ALTER TABLE `smtp` DROP COLUMN `cc`;
ALTER TABLE `smtp` DROP COLUMN `send_rate`;
