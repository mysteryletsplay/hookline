BEGIN TRANSACTION;
CREATE TABLE "attachments" ("id" integer primary key autoincrement,"template_id" bigint,"content" varchar(255),"type" varchar(255),"name" varchar(255) );
INSERT INTO "attachments" VALUES(1,1,'VGVzdA==','text/plain','a.txt');
INSERT INTO "attachments" VALUES(2,2,'VGVzdA==','text/plain','a.txt');
CREATE TABLE "campaigns" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255) NOT NULL ,"created_date" datetime,"completed_date" datetime,"template_id" bigint,"page_id" bigint,"status" varchar(255),"url" varchar(255) , "smtp_id" bigint, "launch_date" DATETIME, send_by_date DATETIME, "organization_id" BIGINT);
INSERT INTO "campaigns" VALUES(1,1,'Q4 1','2026-12-03 17:38:50.46903903+00:00','0001-01-01 00:00:00+00:00',1,1,'In progress','http://127.0.0.1:8391',1,'2026-12-03 17:38:50.46903903+00:00','0001-01-01 00:00:00+00:00',1);
INSERT INTO "campaigns" VALUES(2,1,'Q4 2','2026-12-03 17:38:50.539983726+00:00','0001-01-01 00:00:00+00:00',2,2,'In progress','http://127.0.0.1:8391',2,'2026-12-03 17:38:50.539983726+00:00','0001-01-01 00:00:00+00:00',2);
CREATE TABLE "email_requests" (
    "id" integer primary key autoincrement,
    "user_id" integer,
    "template_id" integer,
    "page_id" integer,
    "first_name" varchar(255),
    "last_name" varchar(255),
    "email" varchar(255),
    "position" varchar(255),
    "url" varchar(255),
    "r_id" varchar(255),
    "from_address" varchar(255)
);
CREATE TABLE "events" ("id" integer primary key autoincrement,"campaign_id" bigint,"email" varchar(255),"time" datetime,"message" varchar(255) , details BLOB);
INSERT INTO "events" VALUES(1,1,'','2026-12-03 17:38:50.472547785+00:00','Campaign Created','');
INSERT INTO "events" VALUES(2,1,'anna1@example.com','2026-12-03 17:38:50.482154464+00:00','Error Sending Email','ENC:v1:4y0XJY4J+doMkpBVUr5uPo2TvXJvE6C3i5v/8Q+C0wWyfHFei4EhPEgy/qMF1LN26eJC5GRJxVoBktCK3lubA4hxhQhDSYGAZduSFbUvJn+7/zl3PTVMhI7GGoRm6eE99G/yKTdkGoa2fU+SZp2cetABBcd9rlnffPmO2UQfvw==');
INSERT INTO "events" VALUES(3,1,'ben1@example.com','2026-12-03 17:38:50.48676982+00:00','Error Sending Email','ENC:v1:085H6B+jiuDb5EZCI9D48L1y3mkTIbAd+7BCDtmLWsFySDsplnUFf5wv6FmLbuQRz0Jdm/tDiaGRv4A9bF4ebvE/d00kIJWIavzxCVi0rM6H6RlGgx/CDx32ZOy0bE3Gvv1M6zkdA+n+Cn0P0NmhdjY191sejEV9kv57TCt2Mw==');
INSERT INTO "events" VALUES(4,2,'','2026-12-03 17:38:50.543334125+00:00','Campaign Created','');
INSERT INTO "events" VALUES(5,2,'anna2@example.com','2026-12-03 17:38:50.55135081+00:00','Error Sending Email','ENC:v1:0S8ewQielnnzyvBFSDHYUJoud3h7SQidGnin9wvBobcRbMENkcAVxg3WUElMQ/b+9Xy0T0EY3eSnYbOL6sJzmjne4M3f7fJSmD0PzzxdaD5zQwNPNHhIdPp6fooCG94jnBRzzzskq/bOaslncyTfBTMzQlCMugoB6h9KZBf9FA==');
INSERT INTO "events" VALUES(6,2,'ben2@example.com','2026-12-03 17:38:50.559129789+00:00','Error Sending Email','ENC:v1:cxjL0Dj+ovp8HtQDEpyB9Veje3w3xbAyNNyEYx0fv6DBaEu0f+E+1rTdBn1xr29nM6afYKdkNW6rVqw+eLeCScBc1e/fsm3FQc9wGN0mSfFPcOXl3NESHRCNkeUSrXEpSKEjH0CSi3nIy8LVrkLQe3RByrJihb8EeW2XqkWXNg==');
INSERT INTO "events" VALUES(7,2,'anna2@example.com','2026-12-03 17:39:02.076681359+00:00','Clicked Link','ENC:v1:CR69PKfjOJjZ8FttEMuuUP84Yr1qraM8qMo6c1iu+wUFRwj6kdYxdMxBGiRfDcUSaC7rSw2K1ckkSSquI3uWYfW8OeIrA+VRP7l0pRM9wE7qDw+Grs2YzfeLL/pIE3sHObN2CBKjZC1+3vaS0AMNw3GppfI5DE8=');
INSERT INTO "events" VALUES(8,2,'anna2@example.com','2026-12-03 17:39:02.133408492+00:00','Submitted Data','ENC:v1:1FgC8EfQgExwRVm2cu/p8kgHuwb+eDbkuxaTM4hvE0oLxG5Dq1PVfSpZ5HlT3mxRfFrLhXVRTx5Qet51o3pG/t0+gA1DvuqEtG2Ozq4WN0kCAg+ncTnz4S63JjrN3Y2Nat3/sSTr9E+8XRfzM+yZzRwj4mzH90+dLcEYsRx7sf9lfjZ/x+v0vdYAmBjkSzSKcHoYQg==');
CREATE TABLE goose_db_version (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                version_id INTEGER NOT NULL,
                is_applied INTEGER NOT NULL,
                tstamp TIMESTAMP DEFAULT (datetime('now'))
            );
INSERT INTO "goose_db_version" VALUES(1,0,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(2,20160118194630,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(3,20160131153104,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(4,20160211211220,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(5,20160217211342,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(6,20160225173824,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(7,20160227180335,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(8,20160317214457,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(9,20160605210903,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(10,20170104220731,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(11,20170219122503,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(12,20170827141312,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(13,20171027213457,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(14,20171208201932,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(15,20180223101813,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(16,20180524203752,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(17,20180527213648,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(18,20180830215615,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(19,20190105192341,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(20,20191104103306,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(21,20200116000000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(22,20200619000000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(23,20200730000000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(24,20200914000000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(25,20201201000000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(26,20220321133237,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(27,20261203000000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(28,20261203120000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(29,20261203130000,1,'2026-12-03 17:38:29');
INSERT INTO "goose_db_version" VALUES(30,20261204000000,1,'2026-12-03 17:38:29');
CREATE TABLE "group_targets" ("group_id" bigint,"target_id" bigint );
INSERT INTO "group_targets" VALUES(1,1);
INSERT INTO "group_targets" VALUES(1,2);
INSERT INTO "group_targets" VALUES(2,3);
INSERT INTO "group_targets" VALUES(2,4);
CREATE TABLE "groups" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255),"modified_date" datetime , "organization_id" BIGINT);
INSERT INTO "groups" VALUES(1,1,'Staff 1','2026-12-03 17:38:50.458076727+00:00',1);
INSERT INTO "groups" VALUES(2,1,'Staff 2','2026-12-03 17:38:50.526729926+00:00',2);
CREATE TABLE headers(
	id integer primary key autoincrement,
	key varchar(255),
	value varchar(255),
	"smtp_id" bigint
);
INSERT INTO "headers" VALUES(1,'X-Sim','org1',1);
INSERT INTO "headers" VALUES(2,'X-Sim','org2',2);
CREATE TABLE "imap" ("user_id" bigint, "host" varchar(255), "port" integer, "username" varchar(255), "password" varchar(255), "modified_date" datetime default CURRENT_TIMESTAMP, "tls" BOOLEAN, "enabled" BOOLEAN, "folder" varchar(255), "restrict_domain" varchar(255), "delete_reported_campaign_email" BOOLEAN, "last_login" datetime, "imap_freq" integer, ignore_cert_errors BOOLEAN);
INSERT INTO "imap" VALUES(1,'127.0.0.1',993,'ENC:v1:MabYKrCbekuUVtel3QYHk25JBnW3vxlrFCVkDWvbGVK4xLrSW5d+6fwfXExT5vk=','ENC:v1:5ctxAmmps9K9TFbITY/2V4l56oY99T5ok50++cl1MdxVVx82+2Pw','2026-12-03 17:39:02.177417228+00:00',1,0,'INBOX','',0,'0001-01-01 00:00:00+00:00',60,0);
CREATE TABLE "mail_logs" (
    "id" integer primary key autoincrement,
    "campaign_id" integer,
    "user_id" integer,
    "send_date" datetime,
    "send_attempt" integer,
    "r_id" varchar(255),
    "processing" boolean);
CREATE TABLE "organizations" (
    "id"            INTEGER PRIMARY KEY AUTOINCREMENT,
    "name"          VARCHAR(255) NOT NULL,
    "slug"          VARCHAR(255) NOT NULL UNIQUE,
    "created_date"  DATETIME,
    "modified_date" DATETIME
);
INSERT INTO "organizations" VALUES(1,'Default Organization','default','2026-12-03 17:38:29','2026-12-03 17:38:29');
INSERT INTO "organizations" VALUES(2,'Acme GmbH','acme-gmbh','2026-12-03 17:38:32.507433525+00:00','2026-12-03 17:38:32.507433525+00:00');
CREATE TABLE "pages" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255),"html" varchar(255),"modified_date" datetime , capture_credentials BOOLEAN, capture_passwords BOOLEAN, redirect_url VARCHAR(255), "awareness_enabled" boolean DEFAULT 0, "awareness_html" text, "organization_id" BIGINT);
INSERT INTO "pages" VALUES(1,1,'Login 1','<html><head></head><body><form method="post" action=""><input name="u"/><input type="password"/></form></body></html>','2026-12-03 17:38:50.43254736+00:00',1,0,'',0,'',1);
INSERT INTO "pages" VALUES(2,1,'Login 2','<html><head></head><body><form method="post" action=""><input name="u"/><input type="password"/></form></body></html>','2026-12-03 17:38:50.503545236+00:00',1,0,'',0,'',2);
CREATE TABLE "permissions" (
    "id"          INTEGER PRIMARY KEY AUTOINCREMENT,
    "slug"        VARCHAR(255) NOT NULL UNIQUE,
    "name"        VARCHAR(255) NOT NULL UNIQUE,
    "description" VARCHAR(255)
);
INSERT INTO "permissions" VALUES(1,'view_objects','View Objects','View objects in Gophish');
INSERT INTO "permissions" VALUES(2,'modify_objects','Modify Objects','Create and edit objects in Gophish');
INSERT INTO "permissions" VALUES(3,'modify_system','Modify System','Manage system-wide configuration');
INSERT INTO "permissions" VALUES(4,'manage_organizations','Manage Organizations','Create, modify, and delete organizations; act across organizations');
CREATE TABLE "results" ("id" integer primary key autoincrement,"campaign_id" bigint,"user_id" bigint,"r_id" varchar(255),"email" varchar(255),"first_name" varchar(255),"last_name" varchar(255),"status" varchar(255) NOT NULL ,"ip" varchar(255),"latitude" real,"longitude" real , position VARCHAR(255), send_date DATETIME, reported boolean default 0, modified_date DATETIME);
INSERT INTO "results" VALUES(1,1,1,'Xk08X4R','anna1@example.com','Anna','A','Error','',0.0,0.0,'Finance','2026-12-03 17:38:50.46903903+00:00',0,'2026-12-03 17:38:50.482154464+00:00');
INSERT INTO "results" VALUES(2,1,1,'AHlpveD','ben1@example.com','Ben','B','Error','',0.0,0.0,'IT','2026-12-03 17:38:50.46903903+00:00',0,'2026-12-03 17:38:50.48676982+00:00');
INSERT INTO "results" VALUES(3,2,1,'31LRoYl','anna2@example.com','Anna','A','Submitted Data','127.0.0.1',0.0,0.0,'Finance','2026-12-03 17:38:50.539983726+00:00',0,'2026-12-03 17:39:02.133408492+00:00');
INSERT INTO "results" VALUES(4,2,1,'Z57iMpG','ben2@example.com','Ben','B','Error','',0.0,0.0,'IT','2026-12-03 17:38:50.539983726+00:00',0,'2026-12-03 17:38:50.559129789+00:00');
CREATE TABLE "role_permissions" (
    "role_id"       INTEGER NOT NULL,
    "permission_id" INTEGER NOT NULL
);
INSERT INTO "role_permissions" VALUES(1,1);
INSERT INTO "role_permissions" VALUES(2,1);
INSERT INTO "role_permissions" VALUES(1,2);
INSERT INTO "role_permissions" VALUES(2,2);
INSERT INTO "role_permissions" VALUES(1,3);
INSERT INTO "role_permissions" VALUES(3,4);
INSERT INTO "role_permissions" VALUES(3,2);
INSERT INTO "role_permissions" VALUES(3,3);
INSERT INTO "role_permissions" VALUES(3,1);
CREATE TABLE "roles" (
    "id"          INTEGER PRIMARY KEY AUTOINCREMENT,
    "slug"        VARCHAR(255) NOT NULL UNIQUE,
    "name"        VARCHAR(255) NOT NULL UNIQUE,
    "description" VARCHAR(255)
);
INSERT INTO "roles" VALUES(1,'admin','Admin','System administrator with full permissions');
INSERT INTO "roles" VALUES(2,'user','User','User role with edit access to objects and campaigns');
INSERT INTO "roles" VALUES(3,'super_admin','Super Admin','Can manage every organization and everything within them');
CREATE TABLE smtp(
	id integer primary key autoincrement,
	user_id bigint,
	interface_type varchar(255),
	name varchar(255),
	host varchar(255),
	username varchar(255),
	password varchar(255),
	from_address varchar(255),
	modified_date datetime default CURRENT_TIMESTAMP,
	ignore_cert_errors BOOLEAN
, "organization_id" BIGINT);
INSERT INTO "smtp" VALUES(1,1,'SMTP','Relay 1','127.0.0.1:2525','ENC:v1:JIGo76tk31dFDcDq2BrqppFjBxICbiLdOSeveH/vDnSSMtXsPHbA','ENC:v1:YWNJk7ZV+e35aFC/cxoxnax2raPndglkfh1OUdgiZ/yY88J0VBwsjeE=','hr@example.com','2026-12-03 17:38:50.445771861+00:00',1,1);
INSERT INTO "smtp" VALUES(2,1,'SMTP','Relay 2','127.0.0.1:2525','ENC:v1:HZ4IIJknAAHYdZ83TUVv0uxA4b4cuzGZ4o4Z+Fr/AAosKz0WVVKT','ENC:v1:a60ZPf9swE3uTDMb7Z84vnpIf7R9cN2PWD8mxn9P2A+Gx4PWTHrRSYk=','hr@example.com','2026-12-03 17:38:50.515480348+00:00',1,2);
CREATE TABLE "targets" ("id" integer primary key autoincrement,"first_name" varchar(255),"last_name" varchar(255),"email" varchar(255),"position" varchar(255) );
INSERT INTO "targets" VALUES(1,'Anna','A','anna1@example.com','Finance');
INSERT INTO "targets" VALUES(2,'Ben','B','ben1@example.com','IT');
INSERT INTO "targets" VALUES(3,'Anna','A','anna2@example.com','Finance');
INSERT INTO "targets" VALUES(4,'Ben','B','ben2@example.com','IT');
CREATE TABLE "templates" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255),"subject" varchar(255),"text" varchar(255),"html" varchar(255),"modified_date" datetime , envelope_sender varchar(255), "organization_id" BIGINT);
INSERT INTO "templates" VALUES(1,1,'Payroll 1','Your payslip','','<html><body>Hi {{.FirstName}} <a href=''{{.URL}}''>open</a></body></html>','2026-12-03 17:38:50.334295879+00:00','',1);
INSERT INTO "templates" VALUES(2,1,'Payroll 2','Your payslip','','<html><body>Hi {{.FirstName}} <a href=''{{.URL}}''>open</a></body></html>','2026-12-03 17:38:50.492004949+00:00','',2);
CREATE TABLE "users" ("id" integer primary key autoincrement,"username" varchar(255) NOT NULL UNIQUE,"hash" varchar(255),"api_key" varchar(255) NOT NULL UNIQUE , "role_id" INTEGER, password_change_required BOOLEAN, last_login datetime, account_locked BOOLEAN, "organization_id" INTEGER);
INSERT INTO "users" VALUES(1,'admin','$2a$10$zvdkR.euSTddyJpcFP7snu0aAzdNg05/.YvoOrI61fuyWngJTD9Ze','fixtureapikey0000000000000000000000000000000000000000000000000001',3,0,'2026-12-03 17:38:32.492017127+00:00',0,1);
INSERT INTO "users" VALUES(2,'acme-admin','$2a$10$SsYljKmLQKF3gLF7oaTJSezXxetis5Pw/oVRLAsdc89wP6d5GE7TG','1651e8015d65b2a308746029c93cf784764a22555d49b53333fc64c271df42e4',1,0,'0001-01-01 00:00:00+00:00',0,2);
CREATE TABLE "webhooks" (
    "id" integer primary key autoincrement,
    "name" varchar(255),
    "url" varchar(1000),
    "secret" varchar(255),
    "is_active" boolean default 0
);
CREATE INDEX "idx_results_campaign_id" ON "results" ("campaign_id");
CREATE INDEX "idx_results_r_id" ON "results" ("r_id");
CREATE INDEX "idx_results_user_id_email" ON "results" ("user_id", "email");
CREATE INDEX "idx_events_campaign_id" ON "events" ("campaign_id");
CREATE INDEX "idx_mail_logs_campaign_id" ON "mail_logs" ("campaign_id");
CREATE INDEX "idx_mail_logs_r_id" ON "mail_logs" ("r_id");
CREATE INDEX "idx_email_requests_r_id" ON "email_requests" ("r_id");
CREATE INDEX "idx_campaigns_user_id" ON "campaigns" ("user_id");
CREATE INDEX "idx_groups_user_id" ON "groups" ("user_id");
CREATE INDEX "idx_templates_user_id" ON "templates" ("user_id");
CREATE INDEX "idx_pages_user_id" ON "pages" ("user_id");
CREATE INDEX "idx_smtp_user_id" ON "smtp" ("user_id");
CREATE INDEX "idx_users_organization_id" ON "users" ("organization_id");
CREATE INDEX "idx_campaigns_organization_id" ON "campaigns" ("organization_id");
CREATE INDEX "idx_groups_organization_id" ON "groups" ("organization_id");
CREATE INDEX "idx_templates_organization_id" ON "templates" ("organization_id");
CREATE INDEX "idx_pages_organization_id" ON "pages" ("organization_id");
CREATE INDEX "idx_smtp_organization_id" ON "smtp" ("organization_id");
DELETE FROM "sqlite_sequence";
INSERT INTO "sqlite_sequence" VALUES('goose_db_version',30);
INSERT INTO "sqlite_sequence" VALUES('roles',3);
INSERT INTO "sqlite_sequence" VALUES('permissions',4);
INSERT INTO "sqlite_sequence" VALUES('organizations',2);
INSERT INTO "sqlite_sequence" VALUES('users',2);
INSERT INTO "sqlite_sequence" VALUES('templates',2);
INSERT INTO "sqlite_sequence" VALUES('attachments',2);
INSERT INTO "sqlite_sequence" VALUES('pages',2);
INSERT INTO "sqlite_sequence" VALUES('smtp',2);
INSERT INTO "sqlite_sequence" VALUES('headers',2);
INSERT INTO "sqlite_sequence" VALUES('groups',2);
INSERT INTO "sqlite_sequence" VALUES('targets',4);
INSERT INTO "sqlite_sequence" VALUES('campaigns',2);
INSERT INTO "sqlite_sequence" VALUES('events',8);
INSERT INTO "sqlite_sequence" VALUES('results',4);
INSERT INTO "sqlite_sequence" VALUES('mail_logs',4);
COMMIT;
