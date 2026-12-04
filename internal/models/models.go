package models

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"time"

	goose "github.com/pressly/goose/v3"

	mysql "github.com/go-sql-driver/mysql"
	"github.com/hookline/hookline/internal/auth"
	"github.com/hookline/hookline/internal/config"

	log "github.com/hookline/hookline/internal/logger"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	gormlogger "gorm.io/gorm/logger"
)

var db *gorm.DB
var conf *config.Config

const MaxDatabaseConnectionAttempts int = 10

// DefaultAdminUsername is the default username for the bootstrap super
// admin user created on a fresh install.
const DefaultAdminUsername = "admin"

// InitialAdminPassword is the environment variable that specifies which
// password to use for the initial root login instead of generating one
// randomly
const InitialAdminPassword = "HOOKLINE_INITIAL_ADMIN_PASSWORD"

// InitialAdminApiToken is the environment variable that specifies the
// API token to seed the initial root login instead of generating one
// randomly
const InitialAdminApiToken = "HOOKLINE_INITIAL_ADMIN_API_TOKEN"

const (
	CampaignInProgress string = "In progress"
	CampaignQueued     string = "Queued"
	CampaignCreated    string = "Created"
	CampaignEmailsSent string = "Emails Sent"
	CampaignComplete   string = "Completed"
	EventSent          string = "Email Sent"
	EventSendingError  string = "Error Sending Email"
	EventOpened        string = "Email Opened"
	EventClicked       string = "Clicked Link"
	EventDataSubmit    string = "Submitted Data"
	EventReported      string = "Email Reported"
	// EventAttachmentOpened: a picture in an attached file that links to
	// the phishing server was loaded. Office usually only loads it once the
	// recipient left Protected View ("Enable Editing").
	EventAttachmentOpened string = "Attachment Opened"
	EventProxyRequest     string = "Proxied request"
	StatusSuccess         string = "Success"
	StatusQueued          string = "Queued"
	StatusSending         string = "Sending"
	StatusUnknown         string = "Unknown"
	StatusScheduled       string = "Scheduled"
	StatusRetry           string = "Retrying"
	Error                 string = "Error"
)

// Flash is used to hold flash information for use in templates.
type Flash struct {
	Type    string
	Message string
}

// Response contains the attributes found in an API response
type Response struct {
	Message string      `json:"message"`
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

// dialectName maps the configured database to the name goose and gorm know
// it by. Anything but MySQL is treated as SQLite, as before.
func dialectName(name string) string {
	if name == "mysql" {
		return "mysql"
	}
	return "sqlite3"
}

// gooseLogger sends the migration log to the HookLine logger.
type gooseLogger struct{}

func (gooseLogger) Fatalf(format string, v ...interface{}) { log.Errorf(format, v...) }
func (gooseLogger) Printf(format string, v ...interface{}) { log.Debugf(format, v...) }

// omitAssociations stops gorm from writing nested structs along with a
// record. Every nested object (attachments, headers, results, ...) is saved
// explicitly where it belongs; saving a campaign must never touch the
// template, page or sending profile it merely references.
func omitAssociations(tx *gorm.DB) {
	tx.Statement.Omits = append(tx.Statement.Omits, clause.Associations)
}

// openDatabase opens the configured database and applies every pending
// migration. The goose_db_version table written by the previous migration
// library has the same layout, so an existing database simply continues
// from the version it is on.
func openDatabase() error {
	var dialector gorm.Dialector
	if dialectName(conf.DBName) == "mysql" {
		dialector = gormmysql.Open(conf.DBPath)
	} else {
		dialector = sqlite.Open(conf.DBPath)
	}
	gormConf := &gorm.Config{
		// Errors are returned to the caller and logged there.
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	}
	var err error
	i := 0
	for {
		db, err = gorm.Open(dialector, gormConf)
		if err == nil {
			break
		}
		if i >= MaxDatabaseConnectionAttempts {
			return err
		}
		i++
		log.Warn("waiting for database to be up...")
		time.Sleep(5 * time.Second)
	}
	if err = db.Callback().Create().Before("gorm:save_before_associations").Register("hookline:omit_associations", omitAssociations); err != nil {
		return err
	}
	if err = db.Callback().Update().Before("gorm:save_before_associations").Register("hookline:omit_associations", omitAssociations); err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxOpenConns(1)

	goose.SetLogger(gooseLogger{})
	if err = goose.SetDialect(dialectName(conf.DBName)); err != nil {
		return err
	}
	return goose.Up(sqlDB, conf.MigrationsPath)
}

func createTemporaryPassword(u *User) error {
	var temporaryPassword string
	fromEnv := false
	if envPassword := os.Getenv(InitialAdminPassword); envPassword != "" {
		temporaryPassword = envPassword
		fromEnv = true
	} else {
		// This will result in a 16 character password which could be viewed as an
		// inconvenience, but it should be ok for now.
		temporaryPassword = auth.GenerateSecureKey(auth.MinPasswordLength)
	}
	hash, err := auth.GeneratePasswordHash(temporaryPassword)
	if err != nil {
		return err
	}
	u.Hash = hash
	// Anytime a temporary password is created, we will force the user
	// to change their password
	u.PasswordChangeRequired = true
	err = db.Save(u).Error
	if err != nil {
		return err
	}
	if fromEnv {
		// The operator already knows this password; don't copy it into the logs.
		log.Infof("Please login with the username %s and the password set in %s", u.Username, InitialAdminPassword)
	} else {
		log.Infof("Please login with the username %s and the password %s", u.Username, temporaryPassword)
	}
	return nil
}

// Setup initializes the database and runs any needed migrations.
//
// First, it establishes a connection to the database, then runs any migrations
// newer than the version the database is on.
//
// Once the database is up-to-date, we create an admin user (if needed) that
// has a randomly generated API key and password.
func Setup(c *config.Config) error {
	// Setup the package-scoped config
	conf = c
	var err error
	// Register certificates for tls encrypted db connections
	if conf.DBSSLCaPath != "" {
		switch conf.DBName {
		case "mysql":
			rootCertPool := x509.NewCertPool()
			pem, err := os.ReadFile(conf.DBSSLCaPath)
			if err != nil {
				log.Error(err)
				return err
			}
			if ok := rootCertPool.AppendCertsFromPEM(pem); !ok {
				log.Error("Failed to append PEM.")
				return err
			}
			err = mysql.RegisterTLSConfig("ssl_ca", &tls.Config{
				RootCAs: rootCertPool,
			})
			if err != nil {
				log.Error(err)
				return err
			}
			// Default database is sqlite3, which supports no tls, as connection
			// is file based
		default:
		}
	}

	// Open the database and migrate it up to the latest version
	if err = openDatabase(); err != nil {
		log.Error(err)
		return err
	}
	// Refuse to start with an encryption key that cannot read the database.
	if err = checkEncryptionConfig(); err != nil {
		log.Error(err)
		return err
	}
	// Create the bootstrap super admin user if no users exist yet. This user
	// is assigned the Super Admin role (able to manage every organization)
	// and is placed into the default organization that the multi-tenant
	// migration creates.
	var userCount int64
	var adminUser User
	db.Model(&User{}).Count(&userCount)
	superAdminRole, err := GetRoleBySlug(RoleSuperAdmin)
	if err != nil {
		log.Error(err)
		return err
	}
	defaultOrg, err := GetDefaultOrganization()
	if err != nil {
		log.Error(err)
		return err
	}
	if userCount == 0 {
		adminUser := User{
			Username:               DefaultAdminUsername,
			Role:                   superAdminRole,
			RoleID:                 superAdminRole.ID,
			Organization:           defaultOrg,
			OrganizationId:         defaultOrg.Id,
			PasswordChangeRequired: true,
		}

		if envToken := os.Getenv(InitialAdminApiToken); envToken != "" {
			adminUser.ApiKey = envToken
		} else {
			adminUser.ApiKey = auth.GenerateSecureKey(auth.APIKeyLength)
		}

		err = db.Save(&adminUser).Error
		if err != nil {
			log.Error(err)
			return err
		}
	}
	// If this is the first time the user is installing Gophish, then we will
	// generate a temporary password for the admin user.
	//
	// We do this here instead of in the block above where the admin is created
	// since there's the chance the user executes Gophish and has some kind of
	// error, then tries restarting it. If they didn't grab the password out of
	// the logs, then they would have lost it.
	//
	// By doing the temporary password here, we will regenerate that temporary
	// password until the user is able to reset the admin password.
	adminUser, err = GetUserByUsername(DefaultAdminUsername)
	switch {
	case err == gorm.ErrRecordNotFound:
		// The bootstrap account was renamed or deleted, which is fine: it
		// can only happen after someone logged in and changed it.
	case err != nil:
		log.Error(err)
		return err
	case adminUser.PasswordChangeRequired:
		err = createTemporaryPassword(&adminUser)
		if err != nil {
			log.Error(err)
			return err
		}
	}
	return ensureSuperAdmin(superAdminRole)
}

// ensureSuperAdmin makes sure at least one account can manage the instance.
// A database upgraded from GoPhish has admins but nobody with the Super
// Admin role (the role is new in HookLine), which would leave the
// organization and user management locked for everyone. In that case the
// oldest administrator is promoted.
func ensureSuperAdmin(superAdminRole Role) error {
	var superAdmins int64
	err := db.Model(&User{}).Where("role_id=?", superAdminRole.ID).Count(&superAdmins).Error
	if err != nil || superAdmins > 0 {
		return err
	}
	adminRole, err := GetRoleBySlug(RoleAdmin)
	if err != nil {
		return err
	}
	var oldest User
	err = db.Where("role_id=?", adminRole.ID).Order("id asc").First(&oldest).Error
	if err == gorm.ErrRecordNotFound {
		log.Warn("No administrator account exists; create one before using organization management")
		return nil
	}
	if err != nil {
		return err
	}
	log.Infof("No Super Admin found; promoting administrator %q to Super Admin", oldest.Username)
	return db.Model(&User{}).Where("id=?", oldest.Id).UpdateColumn("role_id", superAdminRole.ID).Error
}
