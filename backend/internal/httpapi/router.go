package httpapi

import (
	"context"
	"database/sql"
	"io/fs"
	"net/http"
	"time"
)

func New(db *sql.DB, assets fs.FS) http.Handler {
	mux := http.NewServeMux()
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
	return mux
}
