-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied

-- Campaigns, groups, templates, landing pages and sending profiles now
-- belong to an organization instead of to the single user that created
-- them, so everyone working for the same organization shares them and a
-- Super Admin can work inside any organization. Existing rows move to the
-- organization of their creator; rows whose creator no longer exists go
-- to the default organization.
ALTER TABLE `campaigns` ADD COLUMN `organization_id` BIGINT;
UPDATE `campaigns` SET `organization_id` = (SELECT `organization_id` FROM `users` WHERE `users`.`id` = `campaigns`.`user_id`);
UPDATE `campaigns` SET `organization_id` = (SELECT `id` FROM `organizations` WHERE `slug` = 'default') WHERE `organization_id` IS NULL;
CREATE INDEX `idx_campaigns_organization_id` ON `campaigns` (`organization_id`);
ALTER TABLE `groups` ADD COLUMN `organization_id` BIGINT;
UPDATE `groups` SET `organization_id` = (SELECT `organization_id` FROM `users` WHERE `users`.`id` = `groups`.`user_id`);
UPDATE `groups` SET `organization_id` = (SELECT `id` FROM `organizations` WHERE `slug` = 'default') WHERE `organization_id` IS NULL;
CREATE INDEX `idx_groups_organization_id` ON `groups` (`organization_id`);
ALTER TABLE `templates` ADD COLUMN `organization_id` BIGINT;
UPDATE `templates` SET `organization_id` = (SELECT `organization_id` FROM `users` WHERE `users`.`id` = `templates`.`user_id`);
UPDATE `templates` SET `organization_id` = (SELECT `id` FROM `organizations` WHERE `slug` = 'default') WHERE `organization_id` IS NULL;
CREATE INDEX `idx_templates_organization_id` ON `templates` (`organization_id`);
ALTER TABLE `pages` ADD COLUMN `organization_id` BIGINT;
UPDATE `pages` SET `organization_id` = (SELECT `organization_id` FROM `users` WHERE `users`.`id` = `pages`.`user_id`);
UPDATE `pages` SET `organization_id` = (SELECT `id` FROM `organizations` WHERE `slug` = 'default') WHERE `organization_id` IS NULL;
CREATE INDEX `idx_pages_organization_id` ON `pages` (`organization_id`);
ALTER TABLE `smtp` ADD COLUMN `organization_id` BIGINT;
UPDATE `smtp` SET `organization_id` = (SELECT `organization_id` FROM `users` WHERE `users`.`id` = `smtp`.`user_id`);
UPDATE `smtp` SET `organization_id` = (SELECT `id` FROM `organizations` WHERE `slug` = 'default') WHERE `organization_id` IS NULL;
CREATE INDEX `idx_smtp_organization_id` ON `smtp` (`organization_id`);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP INDEX `idx_campaigns_organization_id` ON `campaigns`;
ALTER TABLE `campaigns` DROP COLUMN `organization_id`;
DROP INDEX `idx_groups_organization_id` ON `groups`;
ALTER TABLE `groups` DROP COLUMN `organization_id`;
DROP INDEX `idx_templates_organization_id` ON `templates`;
ALTER TABLE `templates` DROP COLUMN `organization_id`;
DROP INDEX `idx_pages_organization_id` ON `pages`;
ALTER TABLE `pages` DROP COLUMN `organization_id`;
DROP INDEX `idx_smtp_organization_id` ON `smtp`;
ALTER TABLE `smtp` DROP COLUMN `organization_id`;
