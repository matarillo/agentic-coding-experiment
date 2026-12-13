package records

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"
)

type Entry struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Artist    string    `json:"artist"`
	Memo      string    `json:"memo"`
	Created   time.Time `json:"created_at"`
	Updated   time.Time `json:"updated_at"`
	Source    string    `json:"sourceTitle"`
	ImportKey string    `json:"importKey"`
	Tags      []string  `json:"tags"`
}

func Init(db *sql.DB) error {
	_, err := db.Exec(`
 CREATE TABLE IF NOT EXISTS records(
 id INTEGER PRIMARY KEY AUTOINCREMENT, url TEXT NOT NULL, title TEXT NOT NULL,
 artist TEXT NOT NULL,memo TEXT NOT NULL,created_at DATETIME NOT NULL,
 updated_at DATETIME NOT NULL, source_title TEXT NOT NULL, import_key TEXT UNIQUE);
 CREATE TABLE IF NOT EXISTS tags(
 record_id INTEGER REFERENCES records(id) ON DELETE CASCADE,
 name TEXT NOT NULL, PRIMARY KEY(record_id,name));`)
	return err
}

func List(db *sql.DB) ([]Entry, error) {
	rows, err := db.Query(`SELECT id,url,title,artist,memo,created_at,updated_at,source_title,
 coalesce(import_key,''),coalesce(tags.name,'') FROM records LEFT JOIN tags ON id=record_id
 ORDER BY created_at DESC,id DESC,tags.rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Entry{}
	for rows.Next() {
		var e Entry
		var tag string
		if err := rows.Scan(&e.ID, &e.URL, &e.Title, &e.Artist, &e.Memo, &e.Created, &e.Updated, &e.Source, &e.ImportKey, &tag); err != nil {
			return nil, err
		}
		if len(list) == 0 || list[len(list)-1].ID != e.ID {
			e.Tags = []string{}
			list = append(list, e)
		}
		last := &list[len(list)-1]
		if tag != "" {
			last.Tags = append(last.Tags, tag)
		}
	}
	return list, rows.Err()
}

var Invalid = errors.New("http または https の URL を入力してください")
var Conflict = errors.New("記録が変更または削除されました。再読み込みしてください")

func (e *Entry) Key() string {
	return e.Created.In(time.Local).Format("2006-01-02") + " " + e.URL
}

func Save(db *sql.DB, list []Entry, importing bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	seen := map[string]bool{}
	if importing {
		rows, err := tx.Query("SELECT url,created_at,coalesce(import_key,'') FROM records")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e Entry
			if err := rows.Scan(&e.URL, &e.Created, &e.ImportKey); err != nil {
				return err
			}
			seen[e.Key()] = true
			seen[e.ImportKey] = true
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	for i := range list {
		e := &list[i]
		e.URL = strings.TrimSpace(e.URL)
		u, err := url.Parse(e.URL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || strings.ContainsAny(e.URL, "\r\n\t\\") {
			return Invalid
		}
		e.Artist = strings.TrimSpace(e.Artist)
		e.Title = strings.TrimSpace(e.Title)
		now := time.Now().UTC()
		if e.ID == 0 || importing {
			var key any
			e.ImportKey = ""
			if importing {
				if e.Created.IsZero() || e.Created.Year() < 2004 || e.Created.After(now.AddDate(0, 0, 1)) {
					return fmt.Errorf("invalid post date")
				}
				e.Created = e.Created.UTC()
				e.ImportKey = e.Key()
				if seen[e.ImportKey] {
					return Conflict
				}
				seen[e.ImportKey] = true
				key = e.ImportKey
			} else {
				e.Created = now
			}
			r, err := tx.Exec(`INSERT INTO records(url,title,artist,memo,created_at,updated_at,source_title,import_key)
 VALUES(?,?,?,?,?,?,?,?)`, e.URL, e.Title, e.Artist, e.Memo, e.Created, now, e.Source, key)
			if err != nil {
				return err
			}
			if e.ID, err = r.LastInsertId(); err != nil {
				return err
			}
		} else {
			var updated time.Time
			err := tx.QueryRow("SELECT created_at,updated_at,coalesce(import_key,'') FROM records WHERE id=?", e.ID).Scan(&e.Created, &updated, &e.ImportKey)
			if errors.Is(err, sql.ErrNoRows) {
				return Conflict
			}
			if err != nil {
				return err
			}
			if !updated.Equal(e.Updated) {
				return Conflict
			}
			if !now.After(updated) {
				now = updated.Add(time.Nanosecond)
			}
			if _, err := tx.Exec("UPDATE records SET url=?,title=?,artist=?,memo=?,source_title=?,updated_at=? WHERE id=?", e.URL, e.Title, e.Artist, e.Memo, e.Source, now, e.ID); err != nil {
				return err
			}
			if _, err := tx.Exec("DELETE FROM tags WHERE record_id=?", e.ID); err != nil {
				return err
			}
		}
		e.Updated = now
		tags := e.Tags
		e.Tags = []string{}
		for _, raw := range tags {
			tag := strings.ToLower(norm.NFKC.String(strings.TrimSpace(raw)))
			if tag == "" {
				continue
			}
			r, err := tx.Exec("INSERT OR IGNORE INTO tags VALUES(?,?)", e.ID, tag)
			if err != nil {
				return err
			}
			if n, _ := r.RowsAffected(); n > 0 {
				e.Tags = append(e.Tags, tag)
			}
		}
	}
	return tx.Commit()
}
