package main

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/hn275/kobosync/internal/database"
	"github.com/raitucarp/epub"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var allowedMimeTypes map[string]bool = map[string]bool{
	"application/pdf":                true, // .pdf
	"application/epub+zip":           true, // .epub
	"application/x-mobipocket-ebook": true, // .mobi
}

func handleUpload(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	allowed, ok := allowedMimeTypes[contentType]
	if !allowed || !ok {
		http.Error(w, "invalid mime type", http.StatusUnsupportedMediaType)
		return
	}

	fileBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(
			w,
			"failed to read request",
			http.StatusInternalServerError,
		)
		slog.Error("failed to read request body", "error", err)
		return
	}

	var bookHandler bookHandler
	if contentType == "application/epub+zip" {
		bookHandler = &epubHandler{}
	} else {
		panic("MIME type not implemented.")
	}

	if err := bookHandler.newHandler(fileBytes); err != nil {
		http.Error(w, "bad file", http.StatusBadRequest)
		return
	}

	id, err := bookHandler.saveFile()
	if err != nil {
		var sqlErr *sqlite.Error
		if errors.As(err, &sqlErr) &&
			sqlErr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY {
			http.Error(w, "book already exists", http.StatusConflict)
			return
		}

		http.Error(w, "failed to save file", http.StatusInternalServerError)
		slog.Error("failed to save file", "error", err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(id))
}

type bookHandler interface {
	newHandler([]byte) error
	saveFile() (string, error)
}

type epubHandler struct {
	buf     []byte
	eReader epub.Reader
}

func (e *epubHandler) newHandler(buf []byte) error {
	var err error
	e.eReader, err = epub.NewReader(buf)
	if err != nil {
		return err
	}

	e.buf = buf
	return err
}

func (h *epubHandler) saveFile() (string, error) {
	uid := h.eReader.UID()
	title := h.eReader.Title()[0]
	return uid, database.New().NewBook(uid, title, h.buf, database.FormatEPUB)
}
