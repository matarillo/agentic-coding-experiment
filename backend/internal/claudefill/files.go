// Package claudefill hands doubtful song and artist guesses to Claude Code through files
// and applies the decisions it writes back.
//
// A batch is a pair of CSV files in one directory:
// <batch>-request.csv, written by musiclog, and <batch>-result.csv, written by Claude Code.
package claudefill

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Item is one record for Claude Code to check.
type Item struct {
	ID      int64    `json:"id"`
	URL     string   `json:"url"`
	Source  string   `json:"sourceTitle"`
	Channel string   `json:"channel"`
	Title   string   `json:"title"`
	Artist  string   `json:"artist"`
	Locked  []string `json:"locked"` // fields the user entered: "title", "artist"
	Reasons []string `json:"reasons"`
}

// Decision is one line of a result file. Records Claude Code left out need no change.
type Decision struct {
	Line   int
	ID     int64
	Action string // "update" or "skip"
	Title  string
	Artist string
	Note   string
}

var (
	requestHeader = []string{"id", "url", "source_title", "channel", "title", "artist", "locked", "reasons"}
	resultHeader  = []string{"id", "action", "title", "artist", "note"}
	batchName     = regexp.MustCompile(`^\d{8}-\d{6}$`)
	batchInPath   = regexp.MustCompile(`(\d{8}-\d{6})-(request|result)\.csv$`)
	ErrBatch      = errors.New("バッチ名は YYYYMMDD-HHMMSS 形式で指定してください")
	ErrNoRequest  = errors.New("依頼ファイルがありません")
	appendMu      sync.Mutex
)

// Dir is the directory that holds request and result files.
type Dir string

// NewBatch names a batch after the local time it started.
func NewBatch(t time.Time) string {
	return t.In(time.Local).Format("20060102-150405")
}

// BatchOf accepts a batch name or the path of one of its files.
func BatchOf(arg string) (string, error) {
	if batchName.MatchString(arg) {
		return arg, nil
	}
	if m := batchInPath.FindStringSubmatch(filepath.ToSlash(arg)); m != nil {
		return m[1], nil
	}
	return "", ErrBatch
}

func (d Dir) RequestPath(batch string) string {
	return filepath.Join(string(d), batch+"-request.csv")
}

func (d Dir) ResultPath(batch string) string {
	return filepath.Join(string(d), batch+"-result.csv")
}

// Batches lists batch names, newest first.
func (d Dir) Batches() ([]string, error) {
	files, err := filepath.Glob(filepath.Join(string(d), "*-request.csv"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range files {
		if batch, err := BatchOf(f); err == nil {
			names = append(names, batch)
		}
	}
	slices.Sort(names)
	slices.Reverse(names)
	return names, nil
}

// Append adds items to a batch's request file, creating the file with a header.
// The UTF-8 byte order mark lets spreadsheet applications read Japanese text.
func (d Dir) Append(batch string, items []Item) error {
	if !batchName.MatchString(batch) {
		return ErrBatch
	}
	appendMu.Lock()
	defer appendMu.Unlock()
	if err := os.MkdirAll(string(d), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(d.RequestPath(batch), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	w := csv.NewWriter(f)
	if info.Size() == 0 {
		if _, err := f.WriteString("\ufeff"); err != nil {
			f.Close()
			return err
		}
		w.Write(requestHeader)
	}
	for _, it := range items {
		w.Write([]string{strconv.FormatInt(it.ID, 10), it.URL, it.Source, it.Channel, it.Title, it.Artist,
			strings.Join(it.Locked, " "), strings.Join(it.Reasons, " ")})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Requested reads a batch's request file. A record listed twice keeps its last line.
func (d Dir) Requested(batch string) (map[int64]Item, error) {
	rows, err := readCSV(d.RequestPath(batch), requestHeader)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoRequest
	}
	if err != nil {
		return nil, err
	}
	items := map[int64]Item{}
	for _, row := range rows {
		id, err := strconv.ParseInt(row.get("id"), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s %d 行目: id が数値ではありません", filepath.Base(d.RequestPath(batch)), row.line)
		}
		items[id] = Item{ID: id, URL: row.get("url"), Source: row.get("source_title"), Channel: row.get("channel"),
			Title: row.get("title"), Artist: row.get("artist"),
			Locked: strings.Fields(row.get("locked")), Reasons: strings.Fields(row.get("reasons"))}
	}
	return items, nil
}

// Decisions reads a batch's result file. It returns nil without error if Claude Code
// has not written one yet. Problems in single lines are left to Preview.
func (d Dir) Decisions(batch string) ([]Decision, error) {
	rows, err := readCSV(d.ResultPath(batch), resultHeader)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	list := make([]Decision, 0, len(rows))
	for _, row := range rows {
		id, err := strconv.ParseInt(row.get("id"), 10, 64)
		if err != nil {
			id = 0
		}
		list = append(list, Decision{Line: row.line, ID: id, Action: strings.ToLower(row.get("action")),
			Title: row.get("title"), Artist: row.get("artist"), Note: row.get("note")})
	}
	return list, nil
}

type csvRow struct {
	line   int
	values []string
	col    map[string]int
}

func (r csvRow) get(name string) string {
	i, ok := r.col[name]
	if !ok || i >= len(r.values) {
		return ""
	}
	return strings.TrimSpace(r.values[i])
}

// readCSV reads a file whose header must include the given columns, in any order.
func readCSV(path string, required []string) ([]csvRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s が空です", filepath.Base(path))
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	col := map[string]int{}
	for i, name := range header {
		col[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))] = i
	}
	for _, name := range required {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("%s の見出し行に %s 列がありません", filepath.Base(path), name)
		}
	}
	var rows []csvRow
	for {
		values, err := r.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		line, _ := r.FieldPos(0)
		if len(values) == 1 && strings.TrimSpace(values[0]) == "" {
			continue
		}
		rows = append(rows, csvRow{line, values, col})
	}
}
