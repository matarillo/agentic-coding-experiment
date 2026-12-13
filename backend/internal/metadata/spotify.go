package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var spotifyPath = regexp.MustCompile("^/(?:intl-[a-z]{2}/)?track/([a-zA-Z0-9]{22})/?$")

func spotifyTrackID(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || !strings.EqualFold(u.Hostname(), "open.spotify.com") {
		return ""
	}
	if m := spotifyPath.FindStringSubmatch(u.EscapedPath()); m != nil {
		return m[1]
	}
	return ""
}

type spotifyClient struct {
	client          *http.Client
	id, secret      string
	mu              sync.Mutex
	token           string
	expiry, retryAt time.Time
}

var spotify = &spotifyClient{
	client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	id:     strings.TrimSpace(os.Getenv("SPOTIFY_CLIENT_ID")),
	secret: strings.TrimSpace(os.Getenv("SPOTIFY_CLIENT_SECRET")),
}

var errSpotifyLimit = errors.New("Spotify の利用制限中です。時間をおいて再試行してください")
var errSpotifyAuth = errors.New("Spotify の認証に失敗しました。Client ID と Client Secret を確認してください")

// Serialize calls so a batch shares one token and respects Retry-After.
func (s *spotifyClient) lookup(ctx context.Context, id string) (Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.id == "" || s.secret == "" {
		return Info{}, errors.New("Spotify 未設定です。サーバーに SPOTIFY_CLIENT_ID と SPOTIFY_CLIENT_SECRET を設定してください")
	}
	if time.Now().Before(s.retryAt) {
		return Info{}, errSpotifyLimit
	}
	for attempt := 0; attempt < 2; attempt++ {
		if s.token == "" || !time.Now().Before(s.expiry) {
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://accounts.spotify.com/api/token", strings.NewReader("grant_type=client_credentials"))
			if err != nil {
				return Info{}, err
			}
			req.SetBasicAuth(s.id, s.secret)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			var auth struct {
				Token   string `json:"access_token"`
				Seconds int    `json:"expires_in"`
			}
			if err := s.fetch(req, &auth); err != nil {
				return Info{}, err
			}
			if auth.Token == "" || auth.Seconds <= 0 {
				return Info{}, errSpotifyAuth
			}
			s.token = auth.Token
			s.expiry = time.Now().Add(time.Duration(auth.Seconds-30) * time.Second)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.spotify.com/v1/tracks/"+id+"?market=JP", nil)
		if err != nil {
			return Info{}, err
		}
		req.Header.Set("Authorization", "Bearer "+s.token)
		var track struct {
			Name    string
			Artists []struct{ Name string }
		}
		err = s.fetch(req, &track)
		if errors.Is(err, errSpotifyAuth) {
			s.token = ""
			continue
		}
		if err != nil {
			return Info{}, err
		}
		var names []string
		for _, a := range track.Artists {
			if name := strings.TrimSpace(a.Name); name != "" {
				names = append(names, name)
			}
		}
		title := strings.TrimSpace(track.Name)
		if title == "" || len(names) == 0 {
			return Info{}, errors.New("Spotify から曲名またはアーティスト名を取得できませんでした")
		}
		return Info{Title: title, Artist: strings.Join(names, ", "), Source: title}, nil
	}
	return Info{}, errSpotifyAuth
}

func (s *spotifyClient) fetch(req *http.Request, dst any) error {
	res, err := s.client.Do(req)
	if err != nil {
		return errors.New("Spotify に接続できませんでした")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(dst) != nil {
			return errors.New("Spotify の応答を読み取れませんでした")
		}
		return nil
	case http.StatusUnauthorized:
		return errSpotifyAuth
	case http.StatusTooManyRequests:
		seconds, err := strconv.Atoi(res.Header.Get("Retry-After"))
		if err != nil || seconds <= 0 {
			seconds = 30
		}
		s.retryAt = time.Now().Add(time.Duration(seconds) * time.Second)
		return errSpotifyLimit
	default:
		if req.Method == http.MethodPost && res.StatusCode == 400 {
			return errSpotifyAuth
		}
		return fmt.Errorf("Spotify から取得できませんでした（HTTP %d）", res.StatusCode)
	}
}
