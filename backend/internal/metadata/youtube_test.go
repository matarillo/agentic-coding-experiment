package metadata

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestMissingVideoResponse(t *testing.T) {
	for _, status := range []int{200, 400, 401, 403, 404, 410, 429, 500, 503} {
		_, err := readInfo(&http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}"))})
		if err == nil || (err == ErrMissing) != (status == 404 || status == 410) || (err == ErrForbidden) != (status == 403) {
			t.Errorf("status %d produced %v", status, err)
		}
	}
}

func TestYoutube(t *testing.T) {
	for _, raw := range []string{"https://youtu.be/abcdefghijk?t=2", "https://music.youtube.com/watch?v=abcdefghijk", "https://youtube.com/shorts/abcdefghijk"} {
		if VideoID(raw) != "abcdefghijk" {
			t.Error(raw)
		}
	}
	if VideoID("https://other.com/watch?v=abcdefghijk") != "" {
		t.Error("unexpected host")
	}
	info := parse("Fujii Kaze - Matsuri (Official Video)", "Channel")
	if info.Title != "Matsuri" || info.Artist != "Fujii Kaze" {
		t.Fatal(info)
	}
}

func TestUnplayable(t *testing.T) {
	_, err := readInfo(&http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"type":"video"}`))})
	if err != errNoTitle {
		t.Fatal(err)
	}
	for _, status := range []string{"UNPLAYABLE", "OK", "LOGIN_REQUIRED", "ERROR", "LIVE_STREAM_OFFLINE", ""} {
		page := `<script>var ytInitialPlayerResponse = {"playabilityStatus":{"status":"` + status + `","reason":"UNPLAYABLE"}};</script>`
		_, err := playerInfo([]byte(page), "abcdefghijk")
		if (err == ErrUnplayable) != (status == "UNPLAYABLE") {
			t.Error(status)
		}
	}
	for _, raw := range []string{`{"status":"UNPLAYABLE"}`, `ytInitialPlayerResponse={"playabilityStatus":`, `ytInitialPlayerResponse={"other":{"status":"UNPLAYABLE"}}`} {
		if _, err := playerInfo([]byte(raw), "abcdefghijk"); err != errNoTitle {
			t.Error(raw)
		}
	}
}

func TestWatchPageFallback(t *testing.T) {
	for _, status := range []int{401, 403, 404, 429, 503} {
		_, err := readInfo(&http.Response{StatusCode: status})
		if (err == errNoTitle) != (status == 401) {
			t.Fatalf("unexpected fallback for HTTP %d", status)
		}
	}
	const id = "abcdefghijk"
	page := `var ytInitialPlayerResponse = {"playabilityStatus":{"status":"OK","playableInEmbed":false},"videoDetails":{"videoId":"abcdefghijk","title":"帰り道 (Official Audio)","author":"青空楽団 - Topic"}};`
	info, err := playerInfo([]byte(page), id)
	if err != nil || info.Title != "帰り道" || info.Artist != "青空楽団" || info.Source != "帰り道 (Official Audio)" {
		t.Fatal(info, err)
	}
	for _, bad := range []string{strings.Replace(page, "OK", "LOGIN_REQUIRED", 1), strings.Replace(page, id, "12345678901", 1), strings.Replace(page, id, "", 1), strings.Replace(page, info.Source, " ", 1)} {
		if _, err := playerInfo([]byte(bad), id); err != errNoTitle {
			t.Fatal(err)
		}
	}
}
