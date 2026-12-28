package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/hn275/kobosync/internal/database"
	"github.com/raitucarp/epub"
	"github.com/stretchr/testify/assert"
)

func TestHandleBooksNoQuery(t *testing.T) {
	srv := httptest.NewServer(newRouter())
	defer srv.Close()

	const testDBPath = "/tmp/kobosync_TestHandleBooksNoQuery.db"
	_ = os.Remove(testDBPath)
	database.Init(database.DriverSQLite3, testDBPath)
	db := database.New()

	books, err := makeTestData(db)
	assert.Nil(t, err)

	t.Log("Test no url query params")
	res, err := http.Get(fmt.Sprintf("%s/books", srv.URL))
	assert.Nil(t, err, "request error")
	defer res.Body.Close()

	out, err := io.ReadAll(res.Body)
	assert.Nil(t, err, "failed to read response body")

	lines := strings.Split(string(out), "\n")
	assert.Equal(t, len(books), len(lines))

}

func TestHandleBooksQuery(t *testing.T) {
	srv := httptest.NewServer(newRouter())
	defer srv.Close()

	const testDBPath = "/tmp/kobosync_TestHandleBooksQuery.db"

	_ = os.Remove(testDBPath)
	database.Init(database.DriverSQLite3, testDBPath)
	db := database.New()

	createdBooks, err := makeTestData(db)

	t.Log("Test with lastID and limit url query")
	const (
		testLimit = 2
		testIndex = 2
	)
	testUrl := fmt.Sprintf(
		"%s/books?lastID=%s&limit=%d",
		srv.URL,
		url.QueryEscape(createdBooks[testIndex].ID),
		testLimit,
	)
	res, err := http.Get(testUrl)
	assert.Nil(t, err, "request error")
	defer res.Body.Close()

	out, err := io.ReadAll(res.Body)
	assert.Nil(t, err, "failed t read response body")

	lines := strings.Split(string(out), "\n")
	assert.Equal(t, testLimit, len(lines))
}

func TestHandleBookID(t *testing.T) {
	srv := httptest.NewServer(newRouter())
	defer srv.Close()

	const testDBPath = "/tmp/kobosync_TestHandleBooksNoQuery.db"
	_ = os.Remove(testDBPath)
	database.Init(database.DriverSQLite3, testDBPath)
	db := database.New()

	books, err := makeTestData(db)
	assert.Nil(t, err)
	book := books[3]

	getURL := fmt.Sprintf("%s/books/%s", srv.URL, url.QueryEscape(book.ID))
	res, err := http.Get(getURL)
	assert.Nil(t, err)
	defer res.Body.Close()

	hash := sha256.New()
	_, err = io.Copy(hash, res.Body)
	assert.Nil(t, err)

	checksum := hash.Sum(nil)
	assert.Equal(t, book.Checksum[:], checksum[:])

}

func makeTestData(
	db *database.DB,
) ([]database.Book, error) {

	bookPaths := []string{
		"a-field-guide-to-invisible-cheese.epub",
		"geese-with-opinions.epub",
		"my-sock-ran-for-mayor.epub",
		"quantum-pancakes-for-beginners.epub",
		"the-reluctant-toaster.epub",
	}

	conn, mut := db.Conn()
	mut.Lock()
	defer mut.Unlock()

	tx, err := conn.BeginTx(context.Background(), nil)
	if err != nil {
		return nil, err
	}

	stmt, err := conn.Prepare(
		"INSERT INTO books (id, title, checksum, data, format) VALUES (?, ?, ?, ?, ?)",
	)
	if err != nil {
		return nil, err
	}

	for _, bookPath := range bookPaths {

		filePath := fmt.Sprintf("../../artifacts/%s", bookPath)
		b, err := epub.OpenReader(filePath)
		if err != nil {
			return nil, err
		}

		fileBytes, err := os.ReadFile(filePath)
		if err != nil {
			return nil, err
		}

		checksum := sha256.Sum256(fileBytes)
		if _, err := tx.Stmt(stmt).
			Exec(b.UID(), b.Title()[0], checksum[:], fileBytes, database.FormatEPUB); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	rows, err := conn.Query(
		`SELECT id, title, checksum, format FROM books ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]database.Book, 0, len(bookPaths))
	for rows.Next() {
		var b database.Book
		var sum []byte
		if err := rows.Scan(&b.ID, &b.Title, &sum, &b.Format); err != nil {
			return nil, err
		}
		copy(b.Checksum[:], sum)
		books = append(books, b)
	}

	return books, rows.Err()
}
