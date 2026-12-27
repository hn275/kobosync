package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/hn275/kobosync/internal/database"
	_ "github.com/hn275/kobosync/internal/database"
	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

func init() {
	if os.Getenv("DEBUG") == "1" {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}
}

func main() {
	var (
		dbDriver database.Driver
		dbSource string
	)
	if os.Getenv("DEBUG") == "1" {
		dbDriver = database.DriverSQLite3
		dbSource = "/tmp/kobosync.db"
	} else {
		dbDriver = database.DriverLibSQL
		dbSource = fmt.Sprintf(
			"%s?authToken=%s",
			mustEnv("TURSO_SOURCE"),
			mustEnv("TURSO_AUTH_TOKEN"),
		)
	}

	if err := database.Init(dbDriver, dbSource); err != nil {
		log.Fatalf("Failed to connect to database: %e", err)
	}

	http.Handle("/", newRouter())
	slog.Info("Listening on port 8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}

func newRouter() *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/healthcheck", handleHealthCheck).Methods("GET")
	router.Handle("/upload", http.HandlerFunc(handleUpload))
	return router
}

func handleHealthCheck(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("system ok!"))
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		panic(fmt.Sprintf("environment %s not set", k))
	}
	return v
}
