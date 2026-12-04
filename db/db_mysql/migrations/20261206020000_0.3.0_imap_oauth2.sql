-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- Reporting mailbox: OAuth2 sign-in for Microsoft 365 and Google next to
-- the existing username/password login, and a record of failed logins.
-- Ported from Gophish-NG.
--
-- auth_type defaults to 'basic', so existing mailboxes keep working
-- unchanged. The client secret and both tokens are stored encrypted
-- (internal/crypto, "ENC:v1:"), which is why they are TEXT.
ALTER TABLE `imap` ADD COLUMN `auth_type` VARCHAR(255) NOT NULL DEFAULT 'basic';
ALTER TABLE `imap` ADD COLUMN `oauth_provider` VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE `imap` ADD COLUMN `oauth_tenant_id` VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE `imap` ADD COLUMN `oauth_client_id` VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE `imap` ADD COLUMN `oauth_client_secret` TEXT NULL;
ALTER TABLE `imap` ADD COLUMN `oauth_refresh_token` TEXT NULL;
ALTER TABLE `imap` ADD COLUMN `oauth_access_token` TEXT NULL;
ALTER TABLE `imap` ADD COLUMN `oauth_token_expiry` DATETIME NULL;
ALTER TABLE `imap` ADD COLUMN `consecutive_login_errors` INTEGER NOT NULL DEFAULT 0;
ALTER TABLE `imap` ADD COLUMN `last_login_error` VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE `imap` ADD COLUMN `non_campaign_emails_count` INTEGER NOT NULL DEFAULT 0;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
--
-- This removes stored OAuth2 connections; such a mailbox has to be set up
-- again after the migration is re-applied.
ALTER TABLE `imap` DROP COLUMN `non_campaign_emails_count`;
ALTER TABLE `imap` DROP COLUMN `last_login_error`;
ALTER TABLE `imap` DROP COLUMN `consecutive_login_errors`;
ALTER TABLE `imap` DROP COLUMN `oauth_token_expiry`;
ALTER TABLE `imap` DROP COLUMN `oauth_access_token`;
ALTER TABLE `imap` DROP COLUMN `oauth_refresh_token`;
ALTER TABLE `imap` DROP COLUMN `oauth_client_secret`;
ALTER TABLE `imap` DROP COLUMN `oauth_client_id`;
ALTER TABLE `imap` DROP COLUMN `oauth_tenant_id`;
ALTER TABLE `imap` DROP COLUMN `oauth_provider`;
ALTER TABLE `imap` DROP COLUMN `auth_type`;
