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
	defer resp.Body.Close()
	info, err := readInfo(resp)
	if errors.Is(err, errNoTitle) && unplayable(ctx, id) {
		return Info{}, ErrUnplayable
	}
	return info, err
}

// Only check the watch page when oEmbed returned a valid but untitled response.
// Login prompts, timeouts and changes to YouTube's markup must remain retryable.
func unplayable(ctx context.Context, id string) bool {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.youtube.com/watch?v="+id+"&hl=ja", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	page, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return err == nil && playerUnplayable(page)
}

var playerAssignment = regexp.MustCompile(`\bytInitialPlayerResponse\s*=\s*\{`)

func playerUnplayable(page []byte) bool {
	match := playerAssignment.FindIndex(page)
	if match == nil {
		return false
	}
	var player struct{ PlayabilityStatus struct{ Status string } }
	err := json.NewDecoder(bytes.NewReader(page[match[1]-1:])).Decode(&player)
	return err == nil && player.PlayabilityStatus.Status == "UNPLAYABLE"
}

func readInfo(resp *http.Response) (Info, error) {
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
