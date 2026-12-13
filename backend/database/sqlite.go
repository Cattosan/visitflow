package database

import (
	"database/sql"
	"log"
	"os"
	"time"
	"visitflow-project/utils"

	_ "modernc.org/sqlite"
)

// SQLDB holds the shared SQLite connection pool.
var SQLDB *sql.DB

// ConnectDB opens the SQLite database with WAL mode and busy timeout enabled.
func ConnectDB() error {
	var err error
	dbPath := os.Getenv("SQLITE_PATH")
	if dbPath == "" {
		dbPath = "./mockdata/main.db"
	}

	SQLDB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		utils.LogBackendError.Printf("Failed to open sqlite db file at %s: %v", dbPath, err)
		return err
	}

	// SQLite handles single writer cleanly when WAL + busy_timeout are enabled.
	SQLDB.SetMaxOpenConns(10)
	SQLDB.SetMaxIdleConns(5)
	SQLDB.SetConnMaxLifetime(5 * time.Minute)

	if err = SQLDB.Ping(); err != nil {
		utils.LogBackendError.Printf("SQLite ping failed at %s: %v", dbPath, err)
		return err
	}

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA foreign_keys = ON;",
	}
	for _, p := range pragmas {
		if _, err := SQLDB.Exec(p); err != nil {
			utils.LogBackendError.Printf("SQLite pragma %q failed: %v", p, err)
			return err
		}
	}

	utils.LogBackendInfo.Printf("SQLite database connection established on %s", dbPath)
	log.Printf("SQLite database connection established on %s", dbPath)
	return nil
}

func CloseDB() {
	if SQLDB != nil {
		_ = SQLDB.Close()
	}
}
