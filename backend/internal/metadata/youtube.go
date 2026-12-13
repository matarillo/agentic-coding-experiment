package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Info struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Source string `json:"sourceTitle"`
}

var video = regexp.MustCompile("^[a-zA-Z0-9_-]{11}$")
var ErrMissing = errors.New("YouTube で動画が見つかりませんでした")
var suffix = regexp.MustCompile(`(?i)\s*[（(【\[][^）)】\]]*(official|music video|mv|lyrics|audio|公式)[^）)】\]]*[）)】\]]\s*$`)

// VideoID identifies the video independently of the share URL format.
func VideoID(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	var id string
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "youtu.be":
		id = parts[0]
	case "youtube.com", "music.youtube.com", "m.youtube.com", "youtube-nocookie.com":
		if u.Path == "/attribution_link" {
			target, err := url.Parse(u.Query().Get("u"))
			if err == nil && target.Host == "" && target.Path == "/watch" {
				id = target.Query().Get("v")
			}
		} else if u.Path == "/watch" {
			id = u.Query().Get("v")
		} else if len(parts) == 2 && (parts[0] == "embed" || parts[0] == "shorts" || parts[0] == "live") {
			id = parts[1]
		}
	}
	if video.MatchString(id) {
		return id
	}
	return ""
}

func parse(title, author string) Info {
	clean := strings.TrimSpace(suffix.ReplaceAllString(title, ""))
	info := Info{clean, strings.TrimSuffix(author, " - Topic"), title}
	for _, sep := range []string{" - ", " – ", " — ", "「", "『"} {
		if a, t, ok := strings.Cut(clean, sep); ok && a != "" && t != "" {
			info.Artist = strings.TrimSpace(a)
			info.Title = strings.Trim(strings.TrimSpace(t), "」』")
			break
		}
	}
	return info
}

func Lookup(ctx context.Context, raw string) (Info, error) {
	id := VideoID(raw)
	failed := errors.New("YouTube から取得できませんでした。手入力してください")
	if id == "" {
		return Info{}, failed
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	endpoint := "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape("https://www.youtube.com/watch?v="+id)
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return Info{}, failed
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Info{}, failed
	}
	defer resp.Body.Close()
	return readInfo(resp)
}

func readInfo(resp *http.Response) (Info, error) {
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return Info{}, ErrMissing
	}
	var data struct {
		Title  string
		Author string `json:"author_name"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&data) != nil || data.Title == "" {
		return Info{}, errors.New("YouTube から情報を取得できませんでした。時間をおいて再試行してください")
	}
	return parse(data.Title, data.Author), nil
}
