BEGIN TRANSACTION;
CREATE TABLE "attachments" ("id" integer primary key autoincrement,"template_id" bigint,"content" varchar(255),"type" varchar(255),"name" varchar(255) );
INSERT INTO "attachments" VALUES(1,1,'VGVzdA==','text/plain','a.txt');
CREATE TABLE "campaigns" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255) NOT NULL ,"created_date" datetime,"completed_date" datetime,"template_id" bigint,"page_id" bigint,"status" varchar(255),"url" varchar(255) , "smtp_id" bigint, "launch_date" DATETIME, send_by_date DATETIME);
INSERT INTO "campaigns" VALUES(1,1,'Old Campaign','2021-05-04 08:00:00+00:00','2021-05-04 08:00:00+00:00',1,1,'Completed','http://phish.example.com',1,'2021-05-04 08:00:00+00:00','0001-01-01 00:00:00+00:00');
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
INSERT INTO "events" VALUES(1,1,'','2021-05-04 08:00:00+00:00','Campaign Created','');
INSERT INTO "events" VALUES(2,1,'carla@example.com','2021-05-04 08:00:00+00:00','Clicked Link','{"payload":{"rid":["abc1234"]},"browser":{"address":"203.0.113.5","user-agent":"test"}}');
CREATE TABLE goose_db_version (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                version_id INTEGER NOT NULL,
                is_applied INTEGER NOT NULL,
                tstamp TIMESTAMP DEFAULT (datetime('now'))
            );
INSERT INTO "goose_db_version" VALUES(1,0,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(2,20160118194630,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(3,20160131153104,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(4,20160211211220,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(5,20160217211342,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(6,20160225173824,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(7,20160227180335,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(8,20160317214457,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(9,20160605210903,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(10,20170104220731,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(11,20170219122503,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(12,20170827141312,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(13,20171027213457,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(14,20171208201932,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(15,20180223101813,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(16,20180524203752,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(17,20180527213648,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(18,20180830215615,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(19,20190105192341,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(20,20191104103306,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(21,20200116000000,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(22,20200619000000,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(23,20200730000000,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(24,20200914000000,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(25,20201201000000,1,'2026-12-03 17:39:14');
INSERT INTO "goose_db_version" VALUES(26,20220321133237,1,'2026-12-03 17:39:14');
CREATE TABLE "group_targets" ("group_id" bigint,"target_id" bigint );
INSERT INTO "group_targets" VALUES(1,1);
INSERT INTO "group_targets" VALUES(1,2);
CREATE TABLE "groups" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255),"modified_date" datetime );
INSERT INTO "groups" VALUES(1,1,'Old Group','2021-05-04 08:00:00+00:00');
CREATE TABLE headers(
	id integer primary key autoincrement,
	key varchar(255),
	value varchar(255),
	"smtp_id" bigint
);
INSERT INTO "headers" VALUES(1,'X-Old','yes',1);
CREATE TABLE "imap" ("user_id" bigint, "host" varchar(255), "port" integer, "username" varchar(255), "password" varchar(255), "modified_date" datetime default CURRENT_TIMESTAMP, "tls" BOOLEAN, "enabled" BOOLEAN, "folder" varchar(255), "restrict_domain" varchar(255), "delete_reported_campaign_email" BOOLEAN, "last_login" datetime, "imap_freq" integer, ignore_cert_errors BOOLEAN);
INSERT INTO "imap" VALUES(1,'127.0.0.1',993,'reports@example.com','legacy-imap-secret','2021-05-04 08:00:00+00:00',1,0,'INBOX','',0,'0001-01-01 00:00:00+00:00',60,0);
CREATE TABLE "mail_logs" (
    "id" integer primary key autoincrement,
    "campaign_id" integer,
    "user_id" integer,
    "send_date" datetime,
    "send_attempt" integer,
    "r_id" varchar(255),
    "processing" boolean);
CREATE TABLE "pages" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255),"html" varchar(255),"modified_date" datetime , capture_credentials BOOLEAN, capture_passwords BOOLEAN, redirect_url VARCHAR(255));
INSERT INTO "pages" VALUES(1,1,'Old Page','<html><body><form method="post"><input name="u"/></form></body></html>','2021-05-04 08:00:00+00:00',1,0,'');
CREATE TABLE "permissions" (
    "id"          INTEGER PRIMARY KEY AUTOINCREMENT,
    "slug"        VARCHAR(255) NOT NULL UNIQUE,
    "name"        VARCHAR(255) NOT NULL UNIQUE,
    "description" VARCHAR(255)
);
INSERT INTO "permissions" VALUES(1,'view_objects','View Objects','View objects in Gophish');
INSERT INTO "permissions" VALUES(2,'modify_objects','Modify Objects','Create and edit objects in Gophish');
INSERT INTO "permissions" VALUES(3,'modify_system','Modify System','Manage system-wide configuration');
CREATE TABLE "results" ("id" integer primary key autoincrement,"campaign_id" bigint,"user_id" bigint,"r_id" varchar(255),"email" varchar(255),"first_name" varchar(255),"last_name" varchar(255),"status" varchar(255) NOT NULL ,"ip" varchar(255),"latitude" real,"longitude" real , position VARCHAR(255), send_date DATETIME, reported boolean default 0, modified_date DATETIME);
INSERT INTO "results" VALUES(1,1,1,'abc1234','carla@example.com','Carla','C','Clicked Link','203.0.113.5',0.0,0.0,'Sales','2021-05-04 08:00:00+00:00',0,'2021-05-04 08:00:00+00:00');
INSERT INTO "results" VALUES(2,1,1,'def5678','dirk@example.com','Dirk','D','Email Sent','',0.0,0.0,'','2021-05-04 08:00:00+00:00',1,'2021-05-04 08:00:00+00:00');
CREATE TABLE "role_permissions" (
    "role_id"       INTEGER NOT NULL,
    "permission_id" INTEGER NOT NULL
);
INSERT INTO "role_permissions" VALUES(1,1);
INSERT INTO "role_permissions" VALUES(2,1);
INSERT INTO "role_permissions" VALUES(1,2);
INSERT INTO "role_permissions" VALUES(2,2);
INSERT INTO "role_permissions" VALUES(1,3);
CREATE TABLE "roles" (
    "id"          INTEGER PRIMARY KEY AUTOINCREMENT,
    "slug"        VARCHAR(255) NOT NULL UNIQUE,
    "name"        VARCHAR(255) NOT NULL UNIQUE,
    "description" VARCHAR(255)
);
INSERT INTO "roles" VALUES(1,'admin','Admin','System administrator with full permissions');
INSERT INTO "roles" VALUES(2,'user','User','User role with edit access to objects and campaigns');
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
);
INSERT INTO "smtp" VALUES(1,1,'SMTP','Old Relay','127.0.0.1:2525','legacy-user','legacy-secret','it@example.com','2021-05-04 08:00:00+00:00',1);
CREATE TABLE "targets" ("id" integer primary key autoincrement,"first_name" varchar(255),"last_name" varchar(255),"email" varchar(255),"position" varchar(255) );
INSERT INTO "targets" VALUES(1,'Carla','C','carla@example.com','Sales');
INSERT INTO "targets" VALUES(2,'Dirk','D','dirk@example.com','');
CREATE TABLE "templates" ("id" integer primary key autoincrement,"user_id" bigint,"name" varchar(255),"subject" varchar(255),"text" varchar(255),"html" varchar(255),"modified_date" datetime , envelope_sender varchar(255));
INSERT INTO "templates" VALUES(1,1,'Old Template','Invoice','','<html><body>{{.FirstName}} <a href="{{.URL}}">x</a></body></html>','2021-05-04 08:00:00+00:00','');
INSERT INTO "templates" VALUES(2,2,'Operator Template','Hello','hi {{.URL}}','','2021-05-04 08:00:00+00:00','');
CREATE TABLE "users" ("id" integer primary key autoincrement,"username" varchar(255) NOT NULL UNIQUE,"hash" varchar(255),"api_key" varchar(255) NOT NULL UNIQUE , "role_id" INTEGER, password_change_required BOOLEAN, last_login datetime, account_locked BOOLEAN);
INSERT INTO "users" VALUES(1,'admin','$2a$10$zvdkR.euSTddyJpcFP7snu0aAzdNg05/.YvoOrI61fuyWngJTD9Ze','gophishapikey00000000000000000000000000000000000000000000000000001',1,0,'2021-05-04 08:00:00+00:00',0);
INSERT INTO "users" VALUES(2,'operator','$2a$10$zvdkR.euSTddyJpcFP7snu0aAzdNg05/.YvoOrI61fuyWngJTD9Ze','gophishapikey00000000000000000000000000000000000000000000000000002',2,0,'0001-01-01 00:00:00+00:00',0);
CREATE TABLE "webhooks" (
    "id" integer primary key autoincrement,
    "name" varchar(255),
    "url" varchar(1000),
    "secret" varchar(255),
    "is_active" boolean default 0
);
INSERT INTO "webhooks" VALUES(1,'Old hook','http://203.0.113.9/hook','s3cret',0);
DELETE FROM "sqlite_sequence";
INSERT INTO "sqlite_sequence" VALUES('goose_db_version',26);
INSERT INTO "sqlite_sequence" VALUES('roles',2);
INSERT INTO "sqlite_sequence" VALUES('permissions',3);
INSERT INTO "sqlite_sequence" VALUES('users',2);
INSERT INTO "sqlite_sequence" VALUES('templates',2);
INSERT INTO "sqlite_sequence" VALUES('attachments',1);
INSERT INTO "sqlite_sequence" VALUES('pages',1);
INSERT INTO "sqlite_sequence" VALUES('smtp',1);
INSERT INTO "sqlite_sequence" VALUES('headers',1);
INSERT INTO "sqlite_sequence" VALUES('groups',1);
INSERT INTO "sqlite_sequence" VALUES('targets',2);
INSERT INTO "sqlite_sequence" VALUES('campaigns',1);
INSERT INTO "sqlite_sequence" VALUES('results',2);
INSERT INTO "sqlite_sequence" VALUES('events',2);
INSERT INTO "sqlite_sequence" VALUES('webhooks',1);
COMMIT;
