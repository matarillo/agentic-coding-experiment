package claudefill

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"musiclog/internal/metadata"
)

// Row statuses, from the operator's point of view.
const (
	StatusReady    = "ready"    // the proposal can be applied
	StatusManual   = "manual"   // Claude Code could not decide; check by hand
	StatusDone     = "done"     // already applied, or changed by hand after a skip
	StatusConflict = "conflict" // the record changed after the request, so it is left alone
	StatusMissing  = "missing"  // the record was deleted
	StatusInvalid  = "invalid"  // the result line cannot be used
)

type Pair struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`
}

type Row struct {
	ID      int64    `json:"id"`
	Status  string   `json:"status"`
	URL     string   `json:"url"`
	Source  string   `json:"sourceTitle"`
	Reasons []string `json:"reasons"`
	Before  Pair     `json:"before"`  // when requested
	After   Pair     `json:"after"`   // proposed, keeping the fields the user entered
	Current Pair     `json:"current"` // now in the database
	Note    string   `json:"note"`
	Line    int      `json:"line"`
}

type Preview struct {
	Batch     string         `json:"batch"`
	Requested int            `json:"requested"`
	Result    bool           `json:"result"`
	Unchanged int            `json:"unchanged"` // requested records Claude Code judged correct
	Counts    map[string]int `json:"counts"`
	Rows      []Row          `json:"rows,omitempty"`
}

// Preview matches a batch's result with the request and the current records.
func (d Dir) Preview(db *sql.DB, batch string) (Preview, error) {
	if !batchName.MatchString(batch) {
		return Preview{}, ErrBatch
	}
	requested, err := d.Requested(batch)
	if err != nil {
		return Preview{}, err
	}
	decisions, err := d.Decisions(batch)
	if err != nil {
		return Preview{}, err
	}
	p := Preview{Batch: batch, Requested: len(requested), Result: decisions != nil, Counts: map[string]int{}}
	seen := map[int64]bool{}
	for _, dec := range decisions {
		row, err := judge(db, requested, seen, dec)
		if err != nil {
			return Preview{}, err
		}
		p.Counts[row.Status]++
		p.Rows = append(p.Rows, row)
	}
	if p.Result {
		p.Unchanged = len(requested) - len(seen)
	}
	return p, nil
}

func judge(db *sql.DB, requested map[int64]Item, seen map[int64]bool, dec Decision) (Row, error) {
	row := Row{ID: dec.ID, Line: dec.Line, Note: dec.Note, After: Pair{dec.Title, dec.Artist}}
	req, ok := requested[dec.ID]
	switch {
	case !ok:
		row.Status, row.Note = StatusInvalid, "依頼ファイルにない id です"
		return row, nil
	case seen[dec.ID]:
		row.Status, row.Note = StatusInvalid, "同じ id が複数行あります"
		return row, nil
	}
	seen[dec.ID] = true
	row.URL, row.Source, row.Reasons = req.URL, req.Source, req.Reasons
	row.Before = Pair{req.Title, req.Artist}
	if slices.Contains(req.Locked, "title") {
		row.After.Title = req.Title
	}
	if slices.Contains(req.Locked, "artist") {
		row.After.Artist = req.Artist
	}
	var url string
	err := db.QueryRow("SELECT url,title,artist FROM records WHERE id=?", dec.ID).Scan(&url, &row.Current.Title, &row.Current.Artist)
	if errors.Is(err, sql.ErrNoRows) {
		row.Status = StatusMissing
		return row, nil
	}
	if err != nil {
		return row, err
	}
	unchanged := url == req.URL && row.Current == row.Before
	switch dec.Action {
	case "skip":
		row.After = row.Before
		row.Status = StatusManual
		if !unchanged {
			row.Status = StatusDone
		}
	case "update":
		switch {
		case row.After.Title == "" || row.After.Artist == "":
			row.Status, row.Note = StatusInvalid, "update には曲名とアーティストの両方が必要です"
		case row.Current == row.After:
			row.Status = StatusDone
		case !unchanged:
			row.Status = StatusConflict
		default:
			row.Status = StatusReady
		}
	default:
		row.Status, row.Note = StatusInvalid, "action は update か skip にしてください"
	}
	return row, nil
}

// Apply writes the ready proposals whose ids are listed, or all of them if ids is nil.
// Each update re-checks that the record still matches the request, so edits made
// since then are never overwritten.
func (d Dir) Apply(db *sql.DB, batch string, ids []int64) (int, error) {
	p, err := d.Preview(db, batch)
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	applied := 0
	for _, row := range p.Rows {
		if row.Status != StatusReady || (ids != nil && !slices.Contains(ids, row.ID)) {
			continue
		}
		r, err := tx.Exec("UPDATE records SET title=?,artist=?,updated_at=? WHERE id=? AND url=? AND title=? AND artist=?",
			row.After.Title, row.After.Artist, now, row.ID, row.URL, row.Before.Title, row.Before.Artist)
		if err != nil {
			return 0, err
		}
		if n, _ := r.RowsAffected(); n == 1 {
			applied++
		}
	}
	return applied, tx.Commit()
}

// Candidates finds saved YouTube records whose song or artist looks doubtful and
// that no earlier request has listed with the same URL. Applied, skipped and
// hand-edited records are therefore not sent again. Channel names are not
// stored, so channel-based checks are skipped: an artist missing from the video
// title usually came from a reliable "- Topic" channel. Every field may be proposed.
func (d Dir) Candidates(db *sql.DB, limit int) ([]Item, error) {
	listed, err := d.listed()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id,url,title,artist,source_title FROM records
 WHERE source_title<>'' AND video_missing=0 AND video_forbidden=0 AND video_unplayable=0 ORDER BY created_at DESC,id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.URL, &it.Title, &it.Artist, &it.Source); err != nil {
			return nil, err
		}
		if metadata.VideoID(it.URL) == "" || listed[key(it)] {
			continue
		}
		it.Reasons = slices.DeleteFunc(metadata.Review(it.Source, "", it.Title, it.Artist),
			func(r string) bool { return r == metadata.ReasonChannel })
		if len(it.Reasons) == 0 {
			continue
		}
		items = append(items, it)
		if limit > 0 && len(items) == limit {
			break
		}
	}
	return items, rows.Err()
}

func key(it Item) string {
	return fmt.Sprintf("%d\x00%s", it.ID, it.URL)
}

func (d Dir) listed() (map[string]bool, error) {
	batches, err := d.Batches()
	if err != nil {
		return nil, err
	}
	listed := map[string]bool{}
	for _, batch := range batches {
		items, err := d.Requested(batch)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			listed[key(it)] = true
		}
	}
	return listed, nil
}
