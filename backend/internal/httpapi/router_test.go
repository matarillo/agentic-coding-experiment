package httpapi

import (
	"database/sql"
	"musiclog/internal/claudefill"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	_ "modernc.org/sqlite"
)

func TestRoutes(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler := New(db, fstest.MapFS{"index.html": {Data: []byte("musiclog")}}, claudefill.Dir(t.TempDir()))
	for path, want := range map[string]int{
		"/":            http.StatusOK,
		"/api/health":  http.StatusNoContent,
		"/api/unknown": http.StatusNotFound,
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != want {
			t.Errorf("GET %s = %d, want %d", path, response.Code, want)
		}
	}
}
