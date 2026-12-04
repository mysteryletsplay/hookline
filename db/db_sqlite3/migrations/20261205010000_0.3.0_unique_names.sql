-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- The API checks that a name is free and then inserts, in two steps, so two
-- requests at the same time could both pass the check. Since 0.2.0 the
-- objects of all users of an organization are shared as well, so two users
-- may each have brought a "Payroll" template into the same organization.
-- This makes a name unique within its organization at the database level.
-- Ported from Gophish-NG, which scopes by user instead.
--
-- Existing duplicates keep the oldest row's name; the others get their id
-- appended, e.g. "Payroll (17)". Nothing is deleted.
UPDATE "pages" SET "name" = "name" || ' (' || "id" || ')'
WHERE "id" NOT IN (SELECT MIN("id") FROM "pages" GROUP BY "organization_id", "name");

UPDATE "templates" SET "name" = "name" || ' (' || "id" || ')'
WHERE "id" NOT IN (SELECT MIN("id") FROM "templates" GROUP BY "organization_id", "name");

UPDATE "smtp" SET "name" = "name" || ' (' || "id" || ')'
WHERE "id" NOT IN (SELECT MIN("id") FROM "smtp" GROUP BY "organization_id", "name");

UPDATE "groups" SET "name" = "name" || ' (' || "id" || ')'
WHERE "id" NOT IN (SELECT MIN("id") FROM "groups" GROUP BY "organization_id", "name");

CREATE UNIQUE INDEX "idx_pages_organization_name" ON "pages" ("organization_id", "name");
CREATE UNIQUE INDEX "idx_templates_organization_name" ON "templates" ("organization_id", "name");
CREATE UNIQUE INDEX "idx_smtp_organization_name" ON "smtp" ("organization_id", "name");
CREATE UNIQUE INDEX "idx_groups_organization_name" ON "groups" ("organization_id", "name");

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP INDEX "idx_pages_organization_name";
DROP INDEX "idx_templates_organization_name";
DROP INDEX "idx_smtp_organization_name";
DROP INDEX "idx_groups_organization_name";
