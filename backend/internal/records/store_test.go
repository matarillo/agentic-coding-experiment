package records

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestVideoMissingMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "musiclog.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE records(
 id INTEGER PRIMARY KEY AUTOINCREMENT, url TEXT NOT NULL, title TEXT NOT NULL,
 artist TEXT NOT NULL,memo TEXT NOT NULL,created_at DATETIME NOT NULL,
 updated_at DATETIME NOT NULL, source_title TEXT NOT NULL, import_key TEXT UNIQUE);
 INSERT INTO records VALUES (1,'https://youtu.be/00000000000','曲名','','メモ',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,'',NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	read := func(missing bool) []Entry {
		t.Helper()
		if err := Init(db); err != nil {
			t.Fatal(err)
		}
		list, err := List(db)
		if err != nil || len(list) != 1 || list[0].VideoMissing != missing || list[0].Memo != "メモ" || list[0].Title != "曲名" {
			t.Fatalf("unexpected records: %v %v", list, err)
		}
		return list
	}
	write := func(list []Entry) {
		t.Helper()
		if err := Save(db, list, false); err != nil {
			t.Fatal(err)
		}
	}
	list := read(false)
	list[0].VideoMissing = true
	write(list)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	list = read(true)
	list[0].VideoMissing = false
	write(list)
	list = read(false)
	list[0].VideoForbidden = true
	write(list)
	list = read(false)
	if !list[0].VideoForbidden {
		t.Fatal("403 exclusion was lost")
	}
	list[0].VideoForbidden = false
	write(list)
	list = read(false)
	if list[0].VideoForbidden {
		t.Fatal("403 exclusion was not cleared")
	}
	list[0].VideoForbidden = true
	write(list)
	list = read(false)
	list[0].URL = "https://youtu.be/11111111111"
	write(list)
	if read(false)[0].VideoForbidden {
		t.Fatal("URL change retained 403 exclusion")
	}
	list = read(false)
	list[0].VideoUnplayable = true
	write(list)
	list = read(false)
	if !list[0].VideoUnplayable {
		t.Fatal("unplayable exclusion was lost")
	}
	list[0].URL = "https://youtu.be/22222222222"
	write(list)
	if read(false)[0].VideoUnplayable {
		t.Fatal("URL change retained unplayable exclusion")
	}
}
