package config

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	log "github.com/hookline/hookline/internal/logger"
)

var validConfig = []byte(`{
	"admin_server": {
		"listen_url": "127.0.0.1:3333",
		"use_tls": true,
		"cert_path": "gophish_admin.crt",
		"key_path": "gophish_admin.key"
	},
	"phish_server": {
		"listen_url": "0.0.0.0:8080",
		"use_tls": false,
		"cert_path": "example.crt",
		"key_path": "example.key"
	},
	"db_name": "sqlite3",
	"db_path": "gophish.db",
	"migrations_prefix": "db/db_",
	"contact_address": ""
}`)

func createTemporaryConfig(t *testing.T) *os.File {
	f, err := os.CreateTemp("", "gophish-config")
	if err != nil {
		t.Fatalf("unable to create temporary config: %v", err)
	}
	return f
}

func removeTemporaryConfig(t *testing.T, f *os.File) {
	err := f.Close()
	if err != nil {
		t.Fatalf("unable to remove temporary config: %v", err)
	}
}

func TestLoadConfig(t *testing.T) {
	f := createTemporaryConfig(t)
	defer removeTemporaryConfig(t, f)
	_, err := f.Write(validConfig)
	if err != nil {
		t.Fatalf("error writing config to temporary file: %v", err)
	}
	// Load the valid config
	conf, err := LoadConfig(f.Name())
	if err != nil {
		t.Fatalf("error loading config from temporary file: %v", err)
	}

	expectedConfig := &Config{}
	err = json.Unmarshal(validConfig, &expectedConfig)
	if err != nil {
		t.Fatalf("error unmarshaling config: %v", err)
	}
	expectedConfig.MigrationsPath = expectedConfig.MigrationsPath + expectedConfig.DBName + "/migrations"
	expectedConfig.TestFlag = false
	expectedConfig.AdminConf.CSRFKey = ""
	expectedConfig.Logging = &log.Config{}
	if !reflect.DeepEqual(expectedConfig, conf) {
		t.Fatalf("invalid config received. expected %#v got %#v", expectedConfig, conf)
	}

	// Load an invalid config
	_, err = LoadConfig("bogusfile")
	if err == nil {
		t.Fatalf("expected error when loading invalid config, but got %v", err)
	}
}

func TestLoadConfigDatabaseEnvOverride(t *testing.T) {
	f := createTemporaryConfig(t)
	defer removeTemporaryConfig(t, f)
	if _, err := f.Write(validConfig); err != nil {
		t.Fatalf("error writing config to temporary file: %v", err)
	}

	// Empty variables (what an untouched .env passes on) change nothing.
	t.Setenv(DBNameEnvVar, "")
	t.Setenv(DBPathEnvVar, "")
	conf, err := LoadConfig(f.Name())
	if err != nil {
		t.Fatalf("error loading config: %v", err)
	}
	if conf.DBName != "sqlite3" || conf.DBPath != "gophish.db" || conf.MigrationsPath != "db/db_sqlite3/migrations" {
		t.Fatalf("empty variables changed the config: %s %s %s", conf.DBName, conf.DBPath, conf.MigrationsPath)
	}

	t.Setenv(DBNameEnvVar, "mysql")
	t.Setenv(DBPathEnvVar, "user:pass@tcp(db:3306)/hookline")
	conf, err = LoadConfig(f.Name())
	if err != nil {
		t.Fatalf("error loading config: %v", err)
	}
	if conf.DBName != "mysql" || conf.DBPath != "user:pass@tcp(db:3306)/hookline" {
		t.Fatalf("variables were not applied: %s %s", conf.DBName, conf.DBPath)
	}
	// The migrations directory has to follow the overridden driver.
	if conf.MigrationsPath != "db/db_mysql/migrations" {
		t.Fatalf("unexpected migrations path %s", conf.MigrationsPath)
	}
}
