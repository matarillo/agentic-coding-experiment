package metadata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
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
var ErrForbidden = errors.New("YouTube が動画情報へのアクセスを拒否しました（403）")
var ErrUnplayable = errors.New("YouTube で動画を再生できません")
var errNoTitle = errors.New("YouTube から動画タイトルを取得できませんでした")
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
	info, err := readInfo(resp)
	resp.Body.Close()
	if errors.Is(err, errNoTitle) {
		return watchInfo(ctx, id)
	}
	return info, err
}

// oEmbed can deny embedding even when the watch page is publicly playable.
// Login prompts, timeouts and changes to YouTube's markup must remain retryable.
func watchInfo(ctx context.Context, id string) (Info, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.youtube.com/watch?v="+id+"&hl=ja", nil)
	if err != nil {
		return Info{}, errNoTitle
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Info{}, errNoTitle
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Info{}, errNoTitle
	}
	page, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Info{}, errNoTitle
	}
	return playerInfo(page, id)
}

var playerAssignment = regexp.MustCompile(`\bytInitialPlayerResponse\s*=\s*\{`)

func playerInfo(page []byte, id string) (Info, error) {
	match := playerAssignment.FindIndex(page)
	if match == nil {
		return Info{}, errNoTitle
	}
	var player struct {
		PlayabilityStatus struct{ Status string }
		VideoDetails      struct{ VideoID, Title, Author string }
	}
	err := json.NewDecoder(bytes.NewReader(page[match[1]-1:])).Decode(&player)
	details := player.VideoDetails
	if err != nil || (details.VideoID != "" && details.VideoID != id) {
		return Info{}, errNoTitle
	}
	switch player.PlayabilityStatus.Status {
	case "UNPLAYABLE":
		return Info{}, ErrUnplayable
	case "OK":
		if details.VideoID == id && strings.TrimSpace(details.Title) != "" {
			return parse(details.Title, details.Author), nil
		}
	}
	return Info{}, errNoTitle
}

func readInfo(resp *http.Response) (Info, error) {
	if resp.StatusCode == http.StatusUnauthorized {
		return Info{}, errNoTitle
	}
	if resp.StatusCode == http.StatusForbidden {
		return Info{}, ErrForbidden
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return Info{}, ErrMissing
	}
	var data struct {
		Title  string
		Author string `json:"author_name"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&data) != nil {
		return Info{}, errors.New("YouTube から情報を取得できませんでした。時間をおいて再試行してください")
	}
	if strings.TrimSpace(data.Title) == "" {
		return Info{}, errNoTitle
	}
	return parse(data.Title, data.Author), nil
}
