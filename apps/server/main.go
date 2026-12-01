package main

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
	_ "time/tzdata"
)

//go:embed migrations/001_core.sql
var schema string

//go:embed migrations/002_activity.sql
var activitySchema string

//go:embed migrations/003_devices.sql
var deviceSchema string
var version = "dev"

func openStore(path string) (*sql.DB, error) {
	db, e := sql.Open("sqlite", path)
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	if e = initialize(db); e != nil {
		db.Close()
		return nil, e
	}
	return db, nil
}
func initialize(db *sql.DB) error {
	if _, e := db.Exec("PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON"); e != nil {
		return e
	}
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var v int
	if e = tx.QueryRow("PRAGMA user_version").Scan(&v); e != nil {
		return e
	}
	switch v {
	case 0:
		if _, e = tx.Exec(schema); e != nil {
			return e
		}
		if _, e = tx.Exec("PRAGMA user_version=1"); e != nil {
			return e
		}
		fallthrough
	case 1:
		if _, e = tx.Exec(activitySchema); e != nil {
			return e
		}
		if _, e = tx.Exec("PRAGMA user_version=2"); e != nil {
			return e
		}
		fallthrough
	case 2:
		if _, e = tx.Exec(deviceSchema); e != nil {
			return e
		}
		if _, e = tx.Exec("PRAGMA user_version=3"); e != nil {
			return e
		}
	case 3:
	default:
		return fmt.Errorf("unsupported database version %d", v)
	}
	return tx.Commit()
}
func backup(db *sql.DB, dir string) error {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	file, e := os.CreateTemp(dir, ".backup-*")
	if e != nil {
		return e
	}
	name := file.Name()
	defer os.Remove(name)
	if e = file.Close(); e != nil {
		return e
	}
	if _, e = db.Exec("VACUUM INTO ?", name); e != nil {
		return e
	}
	return os.Rename(name, filepath.Join(dir, time.Now().UTC().Format("20060102T150405.000000000Z")+".sqlite"))
}
func env(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}
func main() {
	token := os.Getenv("DEVLOG_TOKEN")
	if token == "" {
		log.Fatal("DEVLOG_TOKEN required")
	}
	zone, e := time.LoadLocation(env("TZ", "UTC"))
	if e != nil {
		log.Fatal(e)
	}
	path := env("DEVLOG_DB", "devlog.sqlite")
	db, e := openStore(path)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	every, e := time.ParseDuration(env("DEVLOG_BACKUP_INTERVAL", "24h"))
	if e != nil || every <= 0 {
		log.Fatal("invalid backup interval")
	}
	go func() {
		tick := time.NewTicker(every)
		defer tick.Stop()
		for range tick.C {
			if e := backup(db, filepath.Join(filepath.Dir(path), "backups")); e != nil {
				log.Printf("backup: %v", e)
			}
		}
	}()
	a := app{db, zone, token}
	server := http.Server{Addr: "127.0.0.1:8080", Handler: a.handler(), ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	log.Fatal(server.ListenAndServe())
}
