package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/hn275/kobosync/internal/database"
	"github.com/raitucarp/epub"
	"github.com/stretchr/testify/assert"
)

func TestHealthCheck(t *testing.T) {
	srv := httptest.NewServer(newRouter())
	defer srv.Close()

	res, err := http.Get(srv.URL + "/healthcheck")
	assert.Nil(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusOK, res.StatusCode, "wrong HTTP status code")
}

func TestUploadEpub(t *testing.T) {
	srv := httptest.NewServer(newRouter())
	defer srv.Close()

	const testDBPath = "/tmp/kobosync_test.db"
	_ = os.Remove(testDBPath)
	database.Init(database.DriverSQLite3, testDBPath)

	const testFile = "../../test.epub"
	ebook, err := epub.OpenReader(testFile)
	assert.Nil(t, err, "can't read epub")

	b, err := os.ReadFile(testFile)
	assert.Nil(t, err, "can't open file")

	// Test first upload
	t.Log("Test first upload, expects HTTP status 201")
	res, err := http.Post(
		srv.URL+"/upload",
		"application/epub+zip",
		bytes.NewReader(b),
	)
	assert.Nil(t, err, "POST request error")
	defer res.Body.Close()

	assert.Equal(
		t,
		http.StatusCreated,
		res.StatusCode,
		"wrong HTTP status code",
	)

	uidBytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	uidResponse := string(uidBytes)
	assert.Equal(t, ebook.UID(), uidResponse)

	// Test database insert
	t.Log("Test database, expects record inserted")
	db := database.New()
	book, err := db.GetBookByID(ebook.UID())
	assert.Nil(t, err)

	expectedChecksum := sha256.Sum256(b)
	assert.Equal(t, ebook.UID(), book.ID)
	assert.Equal(t, ebook.Title()[0], book.Title)
	assert.Equal(t, expectedChecksum, book.Checksum)
	assert.Equal(t, database.FormatEPUB, book.Format)
	assert.Equal(t, b, book.Data)

	// Test duplicate upload
	t.Log("Test duplicate upload, expects HTTP status 409")
	assert.Nil(t, err, "can't open file")
	res, err = http.Post(
		srv.URL+"/upload",
		"application/epub+zip",
		bytes.NewReader(b),
	)
	assert.Nil(t, err, "POST request error")
	defer res.Body.Close()

	assert.Equal(
		t,
		http.StatusConflict,
		res.StatusCode,
		"wrong HTTP status code",
	)
}
