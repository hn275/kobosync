package database

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"log"
	"log/slog"
	"sync"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
	_ "modernc.org/sqlite"
)

type (
	Driver      string
	EBookFormat string
)

const (
	DriverLibSQL  Driver = "libsql"
	DriverSQLite3 Driver = "sqlite"

	FormatEPUB EBookFormat = "epub"
)

type DB struct {
	mut   *sync.Mutex
	sqldb *sql.DB
}

var (
	db *DB = nil

	ErrNotFound = errors.New("book not found")
)

func Init(driver Driver, dataSourceName string) error {
	// slog.SetLogLoggerLevel(slog.LevelDebug) // Go 1.22+
	slog.Debug("Connecting to TURSO")

	sql, err := sql.Open(string(driver), dataSourceName)
	if err != nil {
		return err
	}

	slog.Debug("Database connected")
	db = &DB{&sync.Mutex{}, sql}
	_, err = sql.Exec(`
		CREATE TABLE IF NOT EXISTS books (
			id       TEXT PRIMARY KEY NOT NULL,
			checksum BLOB NOT NULL CHECK (length(checksum) = 32),
			data     BLOB NOT NULL,
			format   TEXT NOT NULL
		)`)
	if err != nil {
		return err
	}
	slog.Debug("Created books table")

	return nil
}

func New() *DB {
	if db == nil {
		log.Fatal("Need to call database.Init")
	}
	return db
}

func (db *DB) NewBook(id string, blob []byte, bookType EBookFormat) error {
	db.mut.Lock()
	defer db.mut.Unlock()

	b := sha256.Sum256(blob)
	_, err := db.sqldb.Exec(
		`INSERT INTO books (id, checksum, data, format) VALUES (?, ?, ?, ?)`,
		id, b[:], blob, bookType,
	)

	return err
}

type Book struct {
	ID       string
	Checksum [32]byte
	Data     []byte
	Format   EBookFormat
}

func (db *DB) GetBookByID(id string) (*Book, error) {
	db.mut.Lock()
	defer db.mut.Unlock()

	var b Book
	buf := make([]byte, 32)
	err := db.sqldb.QueryRow(
		`SELECT id, checksum, data, format FROM books WHERE id = ?`, id,
	).Scan(&b.ID, &buf, &b.Data, &b.Format)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	copy(b.Checksum[:], buf)

	return &b, nil
}
