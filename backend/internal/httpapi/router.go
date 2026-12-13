package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"musiclog/internal/imports"
	"musiclog/internal/metadata"
	"musiclog/internal/records"
	"net/http"
	"strconv"
	"time"
)

func New(db *sql.DB, assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	if err := records.Init(db); err != nil {
		panic(err)
	}
	mux.HandleFunc("GET /api/records", func(w http.ResponseWriter, r *http.Request) {
		list, err := records.List(db)
		respond(w, list, err)
	})
	mux.HandleFunc("POST /api/records", func(w http.ResponseWriter, r *http.Request) {
		var e records.Entry
		if !decode(w, r, &e) {
			return
		}
		list := []records.Entry{e}
		err := records.Save(db, list, false)
		respond(w, list[0], err)
	})
	mux.HandleFunc("DELETE /api/records/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid id", 400)
			return
		}
		_, err = db.Exec("DELETE FROM records WHERE id=?", id)
		respond(w, true, err)
	})
	mux.HandleFunc("POST /api/metadata", func(w http.ResponseWriter, r *http.Request) {
		var e struct{ URL string }
		if !decode(w, r, &e) {
			return
		}
		info, err := metadata.Lookup(r.Context(), e.URL)
		if errors.Is(err, metadata.ErrUnplayable) {
			w.Header().Set("X-YouTube-Status", "UNPLAYABLE")
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		if errors.Is(err, metadata.ErrForbidden) {
			w.Header().Set("X-YouTube-Status", "403")
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		if errors.Is(err, metadata.ErrMissing) {
			http.Error(w, err.Error(), http.StatusGone)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		respond(w, info, nil)
	})
	mux.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<20))
		if err != nil {
			http.Error(w, "ファイルを読み込めません（上限 256 MB）", 413)
			return
		}
		list, err := imports.Parse(b)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		respond(w, list, nil)
	})
	mux.HandleFunc("POST /api/import", func(w http.ResponseWriter, r *http.Request) {
		var list []records.Entry
		if !decode(w, r, &list) {
			return
		}
		err := records.Save(db, list, true)
		respond(w, list, err)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var version int
		if err := db.QueryRowContext(ctx, "PRAGMA schema_version").Scan(&version); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("GET /api/", http.NotFoundHandler())
	mux.Handle("GET /", http.FileServerFS(assets))
	return http.NewCrossOriginProtection().Handler(mux)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<20)).Decode(v) != nil {
		http.Error(w, "入力内容を確認してください", 400)
		return false
	}
	return true
}
func respond(w http.ResponseWriter, v any, err error) {
	switch {
	case errors.Is(err, records.Invalid):
		http.Error(w, err.Error(), 400)
	case errors.Is(err, records.Conflict):
		http.Error(w, err.Error(), 409)
	case err != nil:
		log.Print(err)
		http.Error(w, "データベースの処理に失敗しました", 500)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
}
