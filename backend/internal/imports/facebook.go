package imports

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"musiclog/internal/metadata"
	"musiclog/internal/records"
)

var links = regexp.MustCompile(`https?://[^\s\p{Z}\p{So}<>"「」]+`)
var itunesMusic = regexp.MustCompile(`^/(?:[a-z]{2}/)?(?:album|artist|song|music-video|playlist)/`)
var postFile = regexp.MustCompile(`^(?:your_posts[^/]*|posts(?:_[0-9]+)?)\.json$`)
var invalid = errors.New("Facebook の投稿を JSON 形式で書き出した ZIP または JSON を選んでください")

// Some Facebook exports encode each UTF-8 byte as a Latin-1 code point.
func decode(s string) string {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		if r > 255 {
			return s
		}
		b = append(b, byte(r))
	}
	if utf8.Valid(b) {
		return string(b)
	}
	return s
}

type post struct {
	Timestamp   int64
	Data        []struct{ Post string }
	Attachments []struct {
		Data []struct {
			External struct{ URL string } `json:"external_context"`
		}
	}
}

func music(raw string) string {
	raw = strings.TrimRight(raw, ".,、。)）】』")
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	if u.Hostname() == "l.facebook.com" || u.Hostname() == "lm.facebook.com" {
		raw = u.Query().Get("u")
		u, err = url.Parse(raw)
		if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return ""
		}
	}
	host := strings.ToLower(u.Hostname())
	if host == "itunes.apple.com" && itunesMusic.MatchString(u.Path) {
		return raw
	}
	for _, domain := range []string{"youtube.com", "youtu.be", "spotify.com", "spotify.link", "music.apple.com", "soundcloud.com", "bandcamp.com", "music.amazon.co.jp", "music.amazon.com", "nicovideo.jp", "deezer.com", "tidal.com"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return raw
		}
	}
	return ""
}

// Facebook often repeats an attachment in the post text with a different
// scheme, shortened host, playback offset or tracking query.
func linkIdentity(raw string) string {
	if id := metadata.VideoID(raw); id != "" {
		return "youtube:" + id
	}
	u, _ := url.Parse(raw) // validated by music
	if u.Hostname() == "open.spotify.com" {
		q := u.Query()
		q.Del("si")
		u.RawQuery = q.Encode()
	}
	u.Scheme = "https"
	return u.String()
}

func Parse(data []byte) ([]records.Entry, error) {
	list := []records.Entry{}
	remaining := int64(64 << 20)
	read := func(r io.Reader) error {
		b, err := io.ReadAll(io.LimitReader(r, remaining+1))
		remaining -= int64(len(b))
		if err != nil || remaining < 0 {
			return invalid
		}
		b = bytes.TrimSpace(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}))
		var posts []post
		if len(b) > 0 && b[0] == '{' {
			var wrapper map[string]json.RawMessage
			if json.Unmarshal(b, &wrapper) != nil {
				return invalid
			}
			for key, value := range wrapper {
				if strings.Contains(key, "posts") {
					b = value
					break
				}
			}
		}
		if json.Unmarshal(b, &posts) != nil || posts == nil {
			return invalid
		}
		for _, p := range posts {
			if p.Timestamp <= 0 || p.Timestamp > time.Now().Unix()+86400 {
				continue
			}
			var texts, urls []string
			for _, d := range p.Data {
				if d.Post != "" {
					texts = append(texts, decode(d.Post))
				}
			}
			memo := strings.Join(texts, "\n")
			for _, a := range p.Attachments {
				for _, d := range a.Data {
					urls = append(urls, decode(d.External.URL))
				}
			}
			inPost := map[string]bool{}
			for _, raw := range append(urls, links.FindAllString(memo, -1)...) {
				link := music(raw)
				if link == "" {
					continue
				}
				id := linkIdentity(link)
				if inPost[id] {
					continue
				}
				inPost[id] = true
				list = append(list, records.Entry{Created: time.Unix(p.Timestamp, 0).UTC(), URL: link, Memo: memo, Tags: []string{}})
			}
		}
		return nil
	}
	if bytes.HasPrefix(data, []byte("PK")) {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, invalid
		}
		found := false
		for _, file := range z.File {
			name := strings.ToLower(path.Base(file.Name))
			if !postFile.MatchString(name) {
				continue
			}
			f, err := file.Open()
			if err != nil {
				return nil, invalid
			}
			err = read(f)
			f.Close()
			if err != nil {
				return nil, err
			}
			found = true
		}
		if !found {
			return nil, invalid
		}
	} else if err := read(bytes.NewReader(data)); err != nil {
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Created.After(list[j].Created) })
	seen := map[string]int{}
	unique := list[:0]
	for _, e := range list {
		key := e.Key()
		if i, ok := seen[key]; ok {
			// Duplicate export rows can contain the link alone in one part
			// and the accompanying post text in another.
			if strings.TrimSpace(unique[i].Memo) == "" {
				unique[i].Memo = e.Memo
			}
			continue
		}
		seen[key] = len(unique)
		unique = append(unique, e)
	}
	return unique, nil
}
