package database

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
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

	FormatEPUB EBookFormat = "epub+zip"
)

var bookExtensionMap map[EBookFormat]string = map[EBookFormat]string{
	FormatEPUB: "epub",
}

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
			title    TEXT NOT NULL,
			checksum BLOB NOT NULL CHECK (length(checksum) = 32),
			data     BLOB NOT NULL,
			format   TEXT NOT NULL
		)`)
	if err != nil {
		return err
	}
	slog.Debug("Created base", "file", dataSourceName, "table", "books")

	return nil
}

func New() *DB {
	if db == nil {
		log.Fatal("Need to call database.Init")
	}
	return db
}

func (db *DB) NewBook(
	id, title string,
	blob []byte,
	bookType EBookFormat,
) error {
	db.mut.Lock()
	defer db.mut.Unlock()

	b := sha256.Sum256(blob)
	_, err := db.sqldb.Exec(
		`INSERT INTO books (id, title, checksum, data, format) VALUES (?, ?, ?, ?, ?)`,
		id,
		title,
		b[:],
		blob,
		bookType,
	)

	return err
}

type Book struct {
	ID       string
	Title    string
	Checksum [32]byte
	Data     []byte
	Format   EBookFormat
}

func (b *Book) String() string {
	return fmt.Sprintf(
		"%s %s %s %s.%s",
		b.ID,
		b.Format,
		hex.EncodeToString(b.Checksum[:]),
		b.Title,
		bookExtensionMap[b.Format],
	)
}

func (db *DB) GetBookByID(id string) (*Book, error) {
	db.mut.Lock()
	defer db.mut.Unlock()

	var b Book
	buf := make([]byte, 32)
	err := db.sqldb.QueryRow(
		`SELECT id, title, checksum, data, format FROM books WHERE id = ?`, id,
	).Scan(&b.ID, &b.Title, &buf, &b.Data, &b.Format)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	copy(b.Checksum[:], buf)

	return &b, nil
}

// GetBooks returns up to limit books with id > after, without Data.
// Pass "" for the first page, then the last ID of the previous page.
func (db *DB) GetBooks(after string, limit uint) ([]Book, error) {
	db.mut.Lock()
	defer db.mut.Unlock()

	rows, err := db.sqldb.Query(
		`SELECT id, title, checksum, format FROM books WHERE id > ? ORDER BY id LIMIT ?`,
		after,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]Book, 0, limit)
	for rows.Next() {
		var b Book
		var sum []byte
		if err := rows.Scan(&b.ID, &b.Title, &sum, &b.Format); err != nil {
			return nil, err
		}
		copy(b.Checksum[:], sum)
		books = append(books, b)
	}

	return books, rows.Err()
}

func (db *DB) Conn() (*sql.DB, *sync.Mutex) {
	return db.sqldb, db.mut
}
