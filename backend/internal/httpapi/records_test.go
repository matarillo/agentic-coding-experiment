package httpapi

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"musiclog/internal/claudefill"
	"musiclog/internal/records"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestRecords(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	h := New(db, fstest.MapFS{}, claudefill.Dir(t.TempDir()))
	call := func(method, path string, in any, want int, out any) {
		t.Helper()
		b, ok := in.([]byte)
		if !ok {
			b, err = json.Marshal(in)
			if err != nil {
				t.Fatal(err)
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "/api/"+path, bytes.NewReader(b)))
		if w.Code != want {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		if out != nil {
			if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}
	var e records.Entry
	call("POST", "records", map[string]string{"url": "javascript:alert()"}, 400, nil)
	call("POST", "records", map[string]string{"url": "https://example.org/song"}, 200, &e)
	if e.ID != 1 || e.Created.IsZero() || e.Tags == nil {
		t.Fatal(e)
	}
	e.Title = "曲"
	e.Tags = []string{" ＪＡＺＺ ", "jazz", "冬", " "}
	call("POST", "records", e, 200, nil)
	call("POST", "records", e, 409, nil)
	call("POST", "records", map[string]string{"url": e.URL}, 200, nil)
	var list []records.Entry
	call("GET", "records", nil, 200, &list)
	if len(list) != 2 || list[1].Title != "曲" || len(list[1].Tags) != 2 || list[1].Tags[0] != "jazz" {
		t.Fatal(list)
	}
	call("DELETE", "records/1", nil, 200, nil)
	var count int
	if err := db.QueryRow("SELECT count(*) FROM tags").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, err := z.Create("your_facebook_activity/posts/your_posts_1.json")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write([]byte(`[{"timestamp":1700000000,"data":[{"post":"夜 https://youtu.be/abcdefghijk"}],"attachments":[{"data":[{"external_context":{"url":"https://youtu.be/abcdefghijk"}}]}]},{"timestamp":1700000001,"data":[{"post":"https://example.org"}]}]`))
	if err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	call("POST", "preview", buf.Bytes(), 200, &list)
	if len(list) != 1 || list[0].Created.Unix() != 1700000000 || list[0].Memo != "夜 https://youtu.be/abcdefghijk" {
		t.Fatal(list)
	}
	call("POST", "import", list, 200, nil)
	other := list[0]
	other.URL = "https://open.spotify.com/track/test"
	call("POST", "import", []records.Entry{other, list[0]}, 409, nil)
	call("GET", "records", nil, 200, &list)
	if len(list) != 2 || list[1].ImportKey == "" {
		t.Fatal(list)
	}
}
