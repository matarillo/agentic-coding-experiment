package metadata

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type spotifyTransport func(*http.Request) *http.Response

func (f spotifyTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func TestSpotifyTrackID(t *testing.T) {
	const id = "0123456789ABCDEFGHIJkl"
	for _, prefix := range []string{"track/", "intl-ja/track/"} {
		if got := spotifyTrackID("https://open.spotify.com/" + prefix + id + "?si=x"); got != id {
			t.Fatal(got)
		}
	}
	for _, raw := range []string{"https://open.spotify.com/album/" + id, "https://open.spotify.com/track/short", "https://open.spotify.com.example.org/track/" + id} {
		if spotifyTrackID(raw) != "" {
			t.Fatal(raw)
		}
	}
}

func TestSpotifyLookup(t *testing.T) {
	const id = "0123456789ABCDEFGHIJkl"
	var tokens, tracks int
	status := 200
	s := &spotifyClient{id: "test", secret: "secret", client: &http.Client{Transport: spotifyTransport(func(r *http.Request) *http.Response {
		reply := func(code int, body string) *http.Response {
			return &http.Response{StatusCode: code, Header: http.Header{"Retry-After": {"60"}}, Body: io.NopCloser(strings.NewReader(body))}
		}
		if r.URL.String() == "https://accounts.spotify.com/api/token" {
			user, password, ok := r.BasicAuth()
			if !ok || user != "test" || password != "secret" || r.Method != "POST" || r.FormValue("grant_type") != "client_credentials" {
				t.Fatal("bad token request")
			}
			tokens++
			return reply(200, `{"access_token":"test-token","expires_in":3600}`)
		}
		if r.URL.String() != "https://api.spotify.com/v1/tracks/"+id+"?market=JP" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatal("bad track request")
		}
		tracks++
		if tracks == 1 {
			return reply(401, "")
		}
		return reply(status, `{"name":"Song","artists":[{"name":"A"},{"name":"B"}]}`)
	})}}
	for range 2 {
		info, err := s.lookup(t.Context(), id)
		if err != nil || info.Title != "Song" || info.Artist != "A, B" || info.Source != "Song" || len(info.Review) != 0 {
			t.Fatal(info, err)
		}
	}
	if tokens != 2 || tracks != 3 {
		t.Fatal(tokens, tracks)
	}
	status = 404
	if _, err := s.lookup(t.Context(), id); err == nil || errors.Is(err, ErrMissing) {
		t.Fatal(err)
	}
	status = 429
	for range 2 {
		if _, err := s.lookup(t.Context(), id); !errors.Is(err, errSpotifyLimit) {
			t.Fatal(err)
		}
	}
	if tracks != 5 {
		t.Fatal(tracks)
	}
}
