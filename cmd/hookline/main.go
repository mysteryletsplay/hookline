package main

/*
HookLine - Open-Source Phishing Simulation & Security Awareness Platform

A derivative work based on gophish - Open-Source Phishing Framework.
See NOTICE.md for details on what changed. The original copyright and
permission notice below is preserved as required by the MIT License.

The MIT License (MIT)

Copyright (c) 2013 Jordan Wright

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
import (
	"fmt"
	"github.com/hookline/hookline/internal/audit"
	"net/http"
	"os"
	"os/signal"

	"gopkg.in/alecthomas/kingpin.v2"

	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/controllers"
	"github.com/hookline/hookline/internal/crypto"
	"github.com/hookline/hookline/internal/dialer"
	"github.com/hookline/hookline/internal/fido2"
	"github.com/hookline/hookline/internal/imap"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/middleware"
	"github.com/hookline/hookline/internal/models"
	"github.com/hookline/hookline/internal/webhook"
)

const (
	modeAll   string = "all"
	modeAdmin string = "admin"
	modePhish string = "phish"
)

var (
	configPath    = kingpin.Flag("config", "Location of config.json.").Default("./config.json").String()
	disableMailer = kingpin.Flag("disable-mailer", "Disable the mailer (for use with multi-system deployments)").Bool()
	mode          = kingpin.Flag("mode", fmt.Sprintf("Run the binary in one of the modes (%s, %s or %s)", modeAll, modeAdmin, modePhish)).
			Default("all").Enum(modeAll, modeAdmin, modePhish)

	// serverCmd is the default command: it's what runs when hookline is
	// invoked with no subcommand, e.g. `hookline --mode=admin`, which is how
	// the Docker image and every pre-existing deployment starts it.
	_ = kingpin.Command("server", "Run the HookLine admin and/or phishing server (default).").Default()

	generateKeyCmd = kingpin.Command("generate-key", "Generate a new HOOKLINE_ENCRYPTION_KEY and exit.")

	migrateEncryptionCmd    = kingpin.Command("migrate-encryption", "Encrypt existing plaintext SMTP/IMAP credentials and captured event data with HOOKLINE_ENCRYPTION_KEY.")
	migrateEncryptionDryRun = migrateEncryptionCmd.Flag("dry-run", "Report what would be encrypted without changing the database.").Bool()

	resetWebAuthnCmd  = kingpin.Command("reset-webauthn", "Remove every security key of a user and end their sessions, so they can sign in with their password again.")
	resetWebAuthnUser = resetWebAuthnCmd.Flag("user", "Username of the account.").Required().String()
)

func main() {
	// Load the version
	version, err := os.ReadFile("./VERSION")
	if err != nil {
		log.Fatal(err)
	}
	kingpin.Version(string(version))

	// Parse the CLI flags and load the config
	kingpin.CommandLine.HelpFlag.Short('h')
	selected := kingpin.Parse()

	switch selected {
	case generateKeyCmd.FullCommand():
		runGenerateKey()
		return
	case migrateEncryptionCmd.FullCommand():
		runMigrateEncryption(*configPath, *migrateEncryptionDryRun)
		return
	case resetWebAuthnCmd.FullCommand():
		runResetWebAuthn(*configPath, *resetWebAuthnUser)
		return
	}

	// Load the config
	conf, err := config.LoadConfig(*configPath)
	// Just warn if a contact address hasn't been configured
	if err != nil {
		log.Fatal(err)
	}
	if conf.ContactAddress == "" {
		log.Warnf("No contact address has been configured.")
		log.Warnf("Please consider adding a contact_address entry in your config.json")
	}
	config.Version = string(version)

	// Configure our various upstream clients to make sure that we restrict
	// outbound connections as needed.
	if err := dialer.SetAllowedHosts(conf.AdminConf.AllowedInternalHosts); err != nil {
		log.Fatal(err)
	}
	webhook.SetTransport(&http.Transport{
		DialContext: dialer.Dialer().DialContext,
	})

	err = log.Setup(conf.Logging)
	if err != nil {
		log.Fatal(err)
	}

	if err = audit.Setup(conf.AuditLog); err != nil {
		log.Fatal(err)
	}
	if audit.Enabled() {
		log.Infof("Writing the audit log to %s", conf.AuditLog.Path)
	}

	if err = fido2.Setup(conf.WebAuthn); err != nil {
		log.Fatal(err)
	}
	if fido2.Enabled() {
		log.Infof("Security keys (WebAuthn) are enabled for %s", fido2.RPID())
	}

	// Provide the option to disable the built-in mailer
	// Setup the global variables and settings
	err = models.Setup(conf)
	if err != nil {
		log.Fatal(err)
	}

	// Unlock any maillogs that may have been locked for processing
	// when Gophish was last shutdown.
	err = models.UnlockAllMailLogs()
	if err != nil {
		log.Fatal(err)
	}

	// Create our servers
	adminOptions := []controllers.AdminServerOption{}
	if *disableMailer {
		adminOptions = append(adminOptions, controllers.WithWorker(nil))
	}
	adminConfig := conf.AdminConf
	adminServer := controllers.NewAdminServer(adminConfig, adminOptions...)
	middleware.Store.Options.Secure = adminConfig.UseTLS

	phishConfig := conf.PhishConf
	phishServer := controllers.NewPhishingServer(phishConfig)

	imapMonitor := imap.NewMonitor()
	if *mode == "admin" || *mode == "all" {
		go adminServer.Start()
		if err := imapMonitor.Start(); err != nil {
			log.Fatal(err)
		}
	}
	if *mode == "phish" || *mode == "all" {
		go phishServer.Start()
	}

	// Handle graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
	log.Info("CTRL+C Received... Gracefully shutting down servers")
	if *mode == modeAdmin || *mode == modeAll {
		logShutdown(adminServer.Shutdown())
		logShutdown(imapMonitor.Shutdown())
	}
	if *mode == modePhish || *mode == modeAll {
		logShutdown(phishServer.Shutdown())
	}

}

// runGenerateKey prints a new HOOKLINE_ENCRYPTION_KEY and exits. It needs no
// config or database — it's pure key material for the operator to put in
// their environment before starting HookLine with encryption enabled.
func runGenerateKey() {
	key, err := crypto.GenerateKey()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(key)
	fmt.Fprintln(os.Stderr, "Set this as HOOKLINE_ENCRYPTION_KEY in your environment, then restart HookLine.")
	fmt.Fprintln(os.Stderr, "If you have existing data, run `hookline migrate-encryption` afterwards to encrypt it.")
}

// runMigrateEncryption encrypts any SMTP/IMAP credentials and captured
// event data that were written before HOOKLINE_ENCRYPTION_KEY was set.
func runMigrateEncryption(configPath string, dryRun bool) {
	conf, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := log.Setup(conf.Logging); err != nil {
		log.Fatal(err)
	}
	if err := models.Setup(conf); err != nil {
		log.Fatal(err)
	}

	if !crypto.Enabled() {
		fmt.Fprintln(os.Stderr, "HOOKLINE_ENCRYPTION_KEY is not set. Generate one with `hookline generate-key` and")
		fmt.Fprintln(os.Stderr, "export it in your environment before running this command.")
		os.Exit(1)
	}

	report, err := models.MigrateEncryption(dryRun)
	if err != nil {
		log.Fatal(err)
	}

	verb := "Encrypted"
	if dryRun {
		verb = "Would encrypt"
	}
	fmt.Printf("%s %d SMTP sending profile(s) (%d already encrypted or empty)\n", verb, report.SMTPEncrypted, report.SMTPSkipped)
	fmt.Printf("%s %d IMAP configuration(s) (%d already encrypted or empty)\n", verb, report.IMAPEncrypted, report.IMAPSkipped)
	fmt.Printf("%s %d campaign event(s) (%d already encrypted or empty)\n", verb, report.EventsEncrypted, report.EventsSkipped)
	if dryRun {
		fmt.Println("Dry run: no changes were made. Re-run without --dry-run to apply.")
	}
}

// runResetWebAuthn removes the security keys of a user from the command
// line: the way back in when nobody is left who could do it in the web
// interface, e.g. the only Super Admin lost their key.
func runResetWebAuthn(configPath, username string) {
	conf, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := log.Setup(conf.Logging); err != nil {
		log.Fatal(err)
	}
	if err := audit.Setup(conf.AuditLog); err != nil {
		log.Fatal(err)
	}
	if err := models.Setup(conf); err != nil {
		log.Fatal(err)
	}
	removed, err := resetWebAuthn(username)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Removed %d security key(s) of %s and ended their sessions.\n", removed, username)
	fmt.Println("They can now sign in with their password. Where a key is required, they register a new one at that login.")
}

// resetWebAuthn does the work of runResetWebAuthn on a set up database.
func resetWebAuthn(username string) (int, error) {
	u, err := models.GetUserByUsername(username)
	if err != nil {
		return 0, fmt.Errorf("no user named %q", username)
	}
	removed, err := models.DeleteWebAuthnCredentials(u.Id)
	if err != nil {
		return 0, err
	}
	if err := models.DeleteUserSessions(u.Id); err != nil {
		return removed, err
	}
	audit.Record(audit.Event{Event: audit.EventWebAuthnReset, Outcome: audit.OutcomeSuccess, OrganizationID: u.OrganizationId,
		Actor:   &audit.Actor{Username: "cli"},
		Target:  &audit.Target{Type: "user", ID: u.Id, Name: u.Username},
		Details: map[string]any{"credentials_removed": removed, "via": "cli"}})
	return removed, nil
}

// logShutdown records a component that did not stop cleanly.
func logShutdown(err error) {
	if err != nil {
		log.Error(err)
	}
}
