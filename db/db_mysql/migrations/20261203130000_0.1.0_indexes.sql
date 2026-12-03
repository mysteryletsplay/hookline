-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied

-- Indexes for the lookups the application does all the time: a campaign's
-- results, events and queued mails, a recipient by its tracking id (every
-- open, click and submit on the phishing server), a recipient's history,
-- and each user's or organization's own objects. Without them every one of
-- these is a full table scan.
-- Prefix lengths keep the keys inside InnoDB's 767-byte limit on older row
-- formats.
CREATE INDEX `idx_results_campaign_id` ON `results` (`campaign_id`);
CREATE INDEX `idx_results_r_id` ON `results` (`r_id`(64));
CREATE INDEX `idx_results_user_id_email` ON `results` (`user_id`, `email`(128));
CREATE INDEX `idx_events_campaign_id` ON `events` (`campaign_id`);
CREATE INDEX `idx_mail_logs_campaign_id` ON `mail_logs` (`campaign_id`);
CREATE INDEX `idx_mail_logs_r_id` ON `mail_logs` (`r_id`(64));
CREATE INDEX `idx_email_requests_r_id` ON `email_requests` (`r_id`(64));
CREATE INDEX `idx_campaigns_user_id` ON `campaigns` (`user_id`);
CREATE INDEX `idx_groups_user_id` ON `groups` (`user_id`);
CREATE INDEX `idx_templates_user_id` ON `templates` (`user_id`);
CREATE INDEX `idx_pages_user_id` ON `pages` (`user_id`);
CREATE INDEX `idx_smtp_user_id` ON `smtp` (`user_id`);
CREATE INDEX `idx_users_organization_id` ON `users` (`organization_id`);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP INDEX `idx_results_campaign_id` ON `results`;
DROP INDEX `idx_results_r_id` ON `results`;
DROP INDEX `idx_results_user_id_email` ON `results`;
DROP INDEX `idx_events_campaign_id` ON `events`;
DROP INDEX `idx_mail_logs_campaign_id` ON `mail_logs`;
DROP INDEX `idx_mail_logs_r_id` ON `mail_logs`;
DROP INDEX `idx_email_requests_r_id` ON `email_requests`;
DROP INDEX `idx_campaigns_user_id` ON `campaigns`;
DROP INDEX `idx_groups_user_id` ON `groups`;
DROP INDEX `idx_templates_user_id` ON `templates`;
DROP INDEX `idx_pages_user_id` ON `pages`;
DROP INDEX `idx_smtp_user_id` ON `smtp`;
DROP INDEX `idx_users_organization_id` ON `users`;
