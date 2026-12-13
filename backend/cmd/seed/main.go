package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func mustHash(pw string) string {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	return string(b)
}

func main() {
	dbPath := "./mockdata/main.db"
	_ = os.Remove(dbPath)
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	schema := `
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL UNIQUE,
	full_name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role TEXT NOT NULL CHECK(role IN ('ADMIN', 'SALES')),
	is_active INTEGER NOT NULL DEFAULT 1,
	recovery_email TEXT,
	dob TEXT,
	email_2fa_enabled INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_sessions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	token_hash TEXT NOT NULL,
	expires_at DATETIME NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS entities (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	type TEXT NOT NULL,
	segment TEXT NOT NULL CHECK(segment IN ('B2G', 'B2B')),
	region TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS activities (
	id TEXT PRIMARY KEY,
	entity_id TEXT NOT NULL,
	entity_name TEXT NOT NULL,
	entity_type TEXT NOT NULL,
	segment TEXT NOT NULL CHECK(segment IN ('B2G', 'B2B')),
	region TEXT NOT NULL,
	visit_date TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'NOT_VISITED' CHECK(status IN ('NOT_VISITED', 'VISITED')),
	sales_name TEXT NOT NULL,
	sales_user_id INTEGER,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (sales_user_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_entities_segment_name ON entities(segment, name);
CREATE INDEX IF NOT EXISTS idx_activities_filters ON activities(segment, status, visit_date);
CREATE INDEX IF NOT EXISTS idx_activities_sales ON activities(sales_name, sales_user_id);
CREATE INDEX IF NOT EXISTS idx_activities_entity ON activities(entity_id, entity_name);
`
	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("schema error: %v", err)
	}

	adminHash := mustHash("admin123")
	salesHash := mustHash("sales123")

	users := [][]any{
		{1, "admin", "Admin VisitFlow", "admin@visitflow.local", adminHash, "ADMIN", 1},
		{2, "budi.sales", "Budi Santoso", "budi@visitflow.local", salesHash, "SALES", 1},
		{3, "siti.sales", "Siti Rahma", "siti@visitflow.local", salesHash, "SALES", 1},
		{4, "andi.sales", "Andi Pratama", "andi@visitflow.local", salesHash, "SALES", 1},
	}
	for _, u := range users {
		_, err := db.Exec(`
			INSERT INTO users (id, username, full_name, email, password_hash, role, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, '2026-03-01T08:00:00Z', '2026-03-01T08:00:00Z')
		`, u...)
		if err != nil {
			log.Fatalf("seed user error: %v", err)
		}
	}

	// Master Entities: includes PDF examples + duplicate-name disambiguation pairs (different type)
	entities := [][]any{
		{"ent-001", "Kantor Layanan Melati", "Instansi", "B2G", "Bandung"},
		{"ent-002", "Toko Sinar Jaya", "Perusahaan", "B2B", "Jakarta"},
		{"ent-003", "Kantor Layanan Melati", "Klinik", "B2G", "Surabaya"},
		{"ent-004", "Kantor Layanan Melati", "Perusahaan", "B2B", "Jakarta"},
		{"ent-005", "Toko Sinar Jaya", "Distributor", "B2B", "Bandung"},
		{"ent-006", "Dinas Pendidikan Cendrawasih", "Instansi", "B2G", "Bandung"},
		{"ent-007", "RSUD Harapan Bangsa", "Rumah Sakit", "B2G", "Semarang"},
		{"ent-008", "Balai Latihan Kerja Nusantara", "Lembaga", "B2G", "Yogyakarta"},
		{"ent-009", "PT Karya Teknologi Maju", "Perusahaan", "B2B", "Bandung"},
		{"ent-010", "CV Mandiri Sejahtera", "Perusahaan", "B2B", "Surabaya"},
	}
	for _, e := range entities {
		_, err := db.Exec(`
			INSERT INTO entities (id, name, type, segment, region, created_at)
			VALUES (?, ?, ?, ?, ?, '2026-03-01T08:00:00Z')
		`, e...)
		if err != nil {
			log.Fatalf("seed entity error: %v", err)
		}
	}

	// Activities: includes March 2026 (matches PDF example filter) + Dec 2026 + 2 history-only entities (not in master `entities`) for fallback & dedup testing!
	activities := [][]any{
		{"act-001", "ent-001", "Kantor Layanan Melati", "Instansi", "B2G", "Bandung", "2026-03-15", "VISITED", "Budi Santoso", 2},
		{"act-002", "ent-002", "Toko Sinar Jaya", "Perusahaan", "B2B", "Jakarta", "2026-03-18", "NOT_VISITED", "Siti Rahma", 3},
		{"act-003", "ent-006", "Dinas Pendidikan Cendrawasih", "Instansi", "B2G", "Bandung", "2026-03-20", "VISITED", "Budi Santoso", 2},
		{"act-004", "ent-009", "PT Karya Teknologi Maju", "Perusahaan", "B2B", "Bandung", "2026-03-22", "NOT_VISITED", "Andi Pratama", 4},
		{"act-005", "ent-003", "Kantor Layanan Melati", "Klinik", "B2G", "Surabaya", "2026-03-25", "NOT_VISITED", "Siti Rahma", 3},
		{"act-006", "ent-007", "RSUD Harapan Bangsa", "Rumah Sakit", "B2G", "Semarang", "2026-03-28", "VISITED", "Andi Pratama", 4},
		{"act-007", "ent-004", "Kantor Layanan Melati", "Perusahaan", "B2B", "Jakarta", "2026-12-10", "VISITED", "Budi Santoso", 2},
		{"act-008", "ent-005", "Toko Sinar Jaya", "Distributor", "B2B", "Bandung", "2026-12-12", "NOT_VISITED", "Budi Santoso", 2},
		{"act-009", "ent-008", "Balai Latihan Kerja Nusantara", "Lembaga", "B2G", "Yogyakarta", "2026-12-13", "NOT_VISITED", "Siti Rahma", 3},
		{"act-010", "ent-010", "CV Mandiri Sejahtera", "Perusahaan", "B2B", "Surabaya", "2026-12-14", "NOT_VISITED", "Andi Pratama", 4},
		// History-only entities (intentionally absent from master `entities` table to verify fallback + deduplication!)
		{"act-011", "ent-hist-001", "Dinas Perhubungan Cempaka", "Instansi", "B2G", "Bandung", "2026-03-10", "VISITED", "Budi Santoso", 2},
		{"act-012", "ent-hist-001", "Dinas Perhubungan Cempaka", "Instansi", "B2G", "Bandung", "2026-12-11", "NOT_VISITED", "Siti Rahma", 3},
		{"act-013", "ent-hist-002", "PT Nusantara Logistik", "Perusahaan", "B2B", "Surabaya", "2026-12-09", "VISITED", "Andi Pratama", 4},
	}
	for _, a := range activities {
		_, err := db.Exec(`
			INSERT INTO activities (id, entity_id, entity_name, entity_type, segment, region, visit_date, status, sales_name, sales_user_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '2026-03-01T08:00:00Z', '2026-03-01T08:00:00Z')
		`, a...)
		if err != nil {
			log.Fatalf("seed activity error: %v", err)
		}
	}

	// Verify counts
	for _, tbl := range []string{"users", "entities", "activities", "user_sessions"} {
		var cnt int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + tbl).Scan(&cnt); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-15s : %d rows\n", tbl, cnt)
	}
	fmt.Println("Successfully created and seeded ./mockdata/main.db")
}
