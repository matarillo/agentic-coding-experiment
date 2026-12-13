package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"
	"musiclog/internal/claudefill"
	"musiclog/internal/httpapi"
	"musiclog/internal/records"
)

// Requests and results exchanged with Claude Code, relative to backend/.
const fillDir = claudefill.Dir("../data/claude-fill")

func main() {
	if len(os.Args) > 1 {
		if err := command(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func open() (*sql.DB, error) {
	if err := os.MkdirAll("../data", 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "../data/musiclog.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func command(args []string) error {
	if args[0] != "claude-fill" {
		return fmt.Errorf("不明なコマンドです: %s\n使い方: musiclog（サーバーを起動）または musiclog claude-fill …", args[0])
	}
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	if err := records.Init(db); err != nil {
		return err
	}
	return claudefill.Command(db, fillDir, args[1:], os.Stdout)
}

func run() error {
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	const port = "8080"
	server := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           httpapi.New(db, os.DirFS("../frontend/dist"), fillDir),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("musiclog http://musiclog.localhost:%s", port)
	return server.ListenAndServe()
}
