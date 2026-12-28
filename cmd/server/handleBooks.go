package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hn275/kobosync/internal/database"
)

func handleBooks(w http.ResponseWriter, r *http.Request) {
	urlQuery := r.URL.Query()
	lastID := urlQuery.Get("lastID")

	var (
		limit uint64 = 20
		err   error
	)
	limitQuery := urlQuery.Get("limit")
	if limitQuery != "" {
		limit, err = strconv.ParseUint(limitQuery, 10, 32)
		if err != nil {
			http.Error(w, "invalid query param: limit", http.StatusBadRequest)
			return
		}
	}

	books, err := database.New().GetBooks(lastID, uint(limit))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("failed to fetch books from database", "error", err)
		return
	}

	w.Header().Add("Content-Type", "application/text")
	w.WriteHeader(http.StatusOK)

	out := make([]string, len(books))
	for i, book := range books {
		out[i] = book.String()
	}

	w.Write([]byte(strings.Join(out, "\n")))
}

func handleBookID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bookID, ok := vars["id"]
	if !ok {
		http.Error(w, "can't read book ID", http.StatusInternalServerError)
		return
	}

	book, err := database.New().GetBookByID(bookID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("failed to fetch book", "book-id", bookID, "error", err)
		return
	}

	w.Header().Add("Content-Type", fmt.Sprintf("application/%s", book.Format))
	w.WriteHeader(http.StatusOK)
	w.Write(book.Data)
}
