package claudefill

import (
	"bytes"
	"database/sql"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
	"musiclog/internal/records"
)

func setup(t *testing.T) (*sql.DB, Dir) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if err := records.Init(db); err != nil {
		t.Fatal(err)
	}
	return db, Dir(t.TempDir())
}

func insert(t *testing.T, db *sql.DB, url, source, title, artist string) int64 {
	t.Helper()
	list := []records.Entry{{URL: url, Source: source, Title: title, Artist: artist}}
	if err := records.Save(db, list, false); err != nil {
		t.Fatal(err)
	}
	return list[0].ID
}

func current(t *testing.T, db *sql.DB, id int64) Pair {
	t.Helper()
	var p Pair
	if err := db.QueryRow("SELECT title,artist FROM records WHERE id=?", id).Scan(&p.Title, &p.Artist); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBatchOf(t *testing.T) {
	for arg, want := range map[string]string{
		"20261213-193512": "20261213-193512",
		"data/claude-fill/20261213-193512-result.csv":  "20261213-193512",
		`data\claude-fill\20261213-193512-request.csv`: "20261213-193512",
	} {
		if got, err := BatchOf(arg); err != nil || got != want {
			t.Errorf("BatchOf(%q) = %q, %v", arg, got, err)
		}
	}
	for _, arg := range []string{"../etc/passwd", "2026-12-13", "20261213-193512.csv"} {
		if _, err := BatchOf(arg); err == nil {
			t.Errorf("BatchOf(%q) accepted", arg)
		}
	}
}

func TestRoundTripAndApply(t *testing.T) {
	db, d := setup(t)
	const yt = "https://www.youtube.com/watch?v="
	reversed := insert(t, db, yt+"aaaaaaaaaaa", "スピッツ / ときめきpart1", "スピッツ", "ときめきpart1")
	locked := insert(t, db, yt+"bbbbbbbbbbb", `"Love me tender" by theremin, live`, `Love me tender" by theremin, live`, "手入力の名義")
	edited := insert(t, db, yt+"ccccccccccc", "A - B", "B", "A")
	skipped := insert(t, db, yt+"ddddddddddd", "TVアニメ『X』本PV", "X", "TVアニメ")
	kept := insert(t, db, yt+"eeeeeeeeeee", "Kept - Song", "Song", "Kept")
	batch := NewBatch(time.Date(2026, 12, 13, 19, 35, 12, 0, time.Local))
	items := []Item{
		{ID: reversed, URL: yt + "aaaaaaaaaaa", Source: "スピッツ / ときめきpart1", Channel: "スピッツ", Title: "スピッツ", Artist: "ときめきpart1", Reasons: []string{"reversed"}},
		{ID: locked, URL: yt + "bbbbbbbbbbb", Source: `"Love me tender" by theremin, live`, Title: `Love me tender" by theremin, live`, Artist: "手入力の名義", Locked: []string{"artist"}, Reasons: []string{"split"}},
		{ID: edited, URL: yt + "ccccccccccc", Source: "A - B", Title: "B", Artist: "A"},
		{ID: skipped, URL: yt + "ddddddddddd", Source: "TVアニメ『X』本PV", Title: "X", Artist: "TVアニメ", Reasons: []string{"not_song", "label"}},
		{ID: kept, URL: yt + "eeeeeeeeeee", Source: "Kept - Song", Title: "Song", Artist: "Kept"},
	}
	if err := d.Append(batch, items[:2]); err != nil {
		t.Fatal(err)
	}
	if err := d.Append(batch, items[2:]); err != nil {
		t.Fatal(err)
	}
	got, err := d.Requested(batch)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[locked].Source != items[1].Source || got[locked].Locked[0] != "artist" || got[reversed].Channel != "スピッツ" {
		t.Fatalf("request round trip: %+v", got)
	}
	p, err := d.Preview(db, batch)
	if err != nil || p.Result || p.Requested != 5 {
		t.Fatalf("before result: %+v %v", p, err)
	}

	// The record is edited by hand after the request was written.
	if _, err := db.Exec("UPDATE records SET title='手で直した' WHERE id=?", edited); err != nil {
		t.Fatal(err)
	}
	result := "\ufeffid,action,title,artist,note\n" +
		itoa(reversed) + ",update,ときめきpart1,スピッツ,左右を入れ替え\n" +
		itoa(locked) + `,update,Love me tender,"Clara, theremin",` + "\n" +
		itoa(edited) + ",update,B2,A2,\n" +
		itoa(skipped) + ",skip,,,アニメの予告編\n" +
		"999,update,x,y,\n" +
		itoa(reversed) + ",skip,,,\n"
	if err := os.WriteFile(d.ResultPath(batch), []byte(result), 0600); err != nil {
		t.Fatal(err)
	}
	p, err = d.Preview(db, batch)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{StatusReady: 2, StatusConflict: 1, StatusManual: 1, StatusInvalid: 2}
	for status, n := range want {
		if p.Counts[status] != n {
			t.Errorf("%s: %d, want %d (%+v)", status, p.Counts[status], n, p.Rows)
		}
	}
	if p.Unchanged != 1 {
		t.Errorf("unchanged %d, want 1", p.Unchanged)
	}
	if after := p.Rows[1].After; after != (Pair{"Love me tender", "手入力の名義"}) {
		t.Errorf("locked artist was replaced: %+v", after)
	}

	n, err := d.Apply(db, batch, []int64{reversed})
	if err != nil || n != 1 {
		t.Fatalf("apply selected: %d %v", n, err)
	}
	if c := current(t, db, reversed); c != (Pair{"ときめきpart1", "スピッツ"}) {
		t.Errorf("reversed: %+v", c)
	}
	if c := current(t, db, locked); c.Title != items[1].Title {
		t.Errorf("unselected row changed: %+v", c)
	}
	n, err = d.Apply(db, batch, nil)
	if err != nil || n != 1 {
		t.Fatalf("apply all: %d %v", n, err)
	}
	if c := current(t, db, edited); c != (Pair{"手で直した", "A"}) {
		t.Errorf("hand edit was overwritten: %+v", c)
	}
	p, _ = d.Preview(db, batch)
	if p.Counts[StatusDone] != 2 || p.Counts[StatusReady] != 0 {
		t.Errorf("after apply: %+v", p.Counts)
	}

	var out bytes.Buffer
	if err := Command(db, d, []string{"status"}, &out); err != nil || !strings.Contains(out.String(), "反映済み 2 件") {
		t.Errorf("status: %v\n%s", err, out.String())
	}
}

func TestCandidates(t *testing.T) {
	db, d := setup(t)
	insert(t, db, "https://youtu.be/aaaaaaaaaaa", "BUDGIE - BREADFAN", "BREADFAN", "BUDGIE")
	doubtful := insert(t, db, "https://youtu.be/bbbbbbbbbbb", "TVアニメ『X』ティザーPV", "X", "TVアニメ")
	insert(t, db, "https://open.spotify.com/track/1", "TVアニメ『Y』PV", "Y", "TVアニメ")
	insert(t, db, "https://youtu.be/ccccccccccc", "", "手入力", "手入力")
	// The artist of a "- Topic" upload is not in the title; the channel is not stored.
	insert(t, db, "https://youtu.be/eeeeeeeeeee", "Talkin' Loud", "Talkin' Loud", "Incognito")
	items, err := d.Candidates(db, 0)
	if err != nil || len(items) != 1 || items[0].ID != doubtful {
		t.Fatalf("candidates: %+v %v", items, err)
	}
	var out bytes.Buffer
	if err := Command(db, d, []string{"export"}, &out); err != nil {
		t.Fatal(err)
	}
	// A record already listed is not exported again, even after its values change,
	// until its URL changes.
	if _, err := db.Exec(`UPDATE records SET title='Y' WHERE id=?`, doubtful); err != nil {
		t.Fatal(err)
	}
	if items, err := d.Candidates(db, 0); err != nil || len(items) != 0 {
		t.Fatalf("listed again: %+v %v", items, err)
	}
	if _, err := db.Exec(`UPDATE records SET url='https://youtu.be/ddddddddddd' WHERE id=?`, doubtful); err != nil {
		t.Fatal(err)
	}
	if items, err := d.Candidates(db, 0); err != nil || len(items) != 1 {
		t.Fatalf("new URL: %+v %v", items, err)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
