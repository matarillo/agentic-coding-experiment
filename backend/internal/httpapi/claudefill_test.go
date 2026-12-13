package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"testing/fstest"

	"musiclog/internal/claudefill"
	"musiclog/internal/records"
)

func TestClaudeFill(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	dir := claudefill.Dir(t.TempDir())
	h := New(db, fstest.MapFS{}, dir)
	call := func(method, path string, in any, want int, out any) {
		t.Helper()
		b, _ := json.Marshal(in)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "/api/"+path, bytes.NewReader(b)))
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		if out != nil {
			if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}
	var e records.Entry
	call("POST", "records", records.Entry{URL: "https://youtu.be/aaaaaaaaaaa", Title: "スピッツ", Artist: "ヘビーメロウ", Source: "スピッツ / ヘビーメロウ"}, 200, &e)
	item := claudefill.Item{ID: e.ID, URL: e.URL, Source: e.Source, Channel: "スピッツ", Title: e.Title, Artist: e.Artist, Reasons: []string{"reversed"}}
	call("POST", "claude-fill/latest/requests", []claudefill.Item{item}, 404, nil)
	call("POST", "claude-fill/20261213-193512/requests", []claudefill.Item{item}, 200, nil)

	var list []claudefill.Preview
	call("GET", "claude-fill", nil, 200, &list)
	if len(list) != 1 || list[0].Requested != 1 || list[0].Result {
		t.Fatalf("list: %+v", list)
	}
	result := "id,action,title,artist,note\n" + strconv.FormatInt(e.ID, 10) + ",update,ヘビーメロウ,スピッツ,\n"
	if err := os.WriteFile(dir.ResultPath("20261213-193512"), []byte(result), 0600); err != nil {
		t.Fatal(err)
	}
	var p claudefill.Preview
	call("GET", "claude-fill/20261213-193512", nil, 200, &p)
	if len(p.Rows) != 1 || p.Rows[0].Status != claudefill.StatusReady {
		t.Fatalf("preview: %+v", p)
	}
	var applied struct {
		Applied int
		Preview claudefill.Preview
	}
	call("POST", "claude-fill/20261213-193512/apply", map[string]any{"ids": []int64{}}, 200, &applied)
	if applied.Applied != 0 {
		t.Fatalf("an empty selection applied %d", applied.Applied)
	}
	call("POST", "claude-fill/20261213-193512/apply", map[string]any{"ids": []int64{e.ID}}, 200, &applied)
	if applied.Applied != 1 || applied.Preview.Counts[claudefill.StatusDone] != 1 {
		t.Fatalf("apply: %+v", applied)
	}
	call("GET", "claude-fill/20261299-999999", nil, 404, nil)
}
