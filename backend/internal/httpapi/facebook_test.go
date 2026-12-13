package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"musiclog/internal/claudefill"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"

	"musiclog/internal/records"
)

// Opt in with a local export. Never log post contents, URLs or file names.
func TestLocalFacebookExport(t *testing.T) {
	path := os.Getenv("MUSICLOG_FACEBOOK_EXPORT")
	if path == "" {
		t.Skip("set MUSICLOG_FACEBOOK_EXPORT to test a local archive")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal("cannot open export")
	}
	defer file.Close()
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	h := New(db, fstest.MapFS{}, claudefill.Dir(t.TempDir()))
	preview := httptest.NewRecorder()
	h.ServeHTTP(preview, httptest.NewRequest("POST", "/api/preview", file))
	if preview.Code != 200 {
		t.Fatalf("preview HTTP %d", preview.Code)
	}
	var list []records.Entry
	if err := json.Unmarshal(preview.Body.Bytes(), &list); err != nil || len(list) == 0 {
		t.Fatal("expected nonempty preview")
	}
	expected := map[string]records.Entry{}
	memos, japanese := 0, 0
	for _, e := range list {
		expected[e.Key()] = e
		if e.Memo != "" {
			memos++
		}
		if strings.ContainsFunc(e.Memo, func(r rune) bool { return unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) }) {
			japanese++
		}
	}
	t.Logf("preview %d, unique %d, with memo %d, with Japanese text %d", len(list), len(expected), memos, japanese)
	for _, want := range []int{200, 409} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/import", bytes.NewReader(preview.Body.Bytes())))
		if w.Code != want {
			t.Fatalf("import HTTP %d, expected %d", w.Code, want)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/records", nil))
	var saved []records.Entry
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &saved) != nil || len(saved) != len(list) {
		t.Fatal("saved record count mismatch")
	}
	for _, e := range saved {
		original, ok := expected[e.ImportKey]
		if !ok || e.Memo != original.Memo || e.URL != original.URL || !e.Created.Equal(original.Created) {
			t.Fatal("saved content differs from preview")
		}
		delete(expected, e.ImportKey)
	}
}
