package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"
	"musiclog/internal/httpapi"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := os.MkdirAll("../data", 0700); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "../data/musiclog.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return err
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           httpapi.New(db, os.DirFS("../frontend/dist")),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("musiclog http://%s", server.Addr)
	return server.ListenAndServe()
}
