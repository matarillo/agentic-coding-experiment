package imports

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestSplitArchive(t *testing.T) {
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	add := func(name, body string) {
		t.Helper()
		f, err := z.Create("your_facebook_activity/posts/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add("your_posts__check_ins__photos_and_videos_1", `[
 {"timestamp":1700000000,"attachments":[{"data":[{"external_context":{"url":"https://www.youtube.com/watch?v=abcdefghijk"}}]}]}
 ]`)
	add("your_posts__check_ins__photos_and_videos_2", `[
 {"timestamp":1700000000,"attachments":[{"data":[{"external_context":{"url":"https://www.youtube.com/watch?v=abcdefghijk"}}]}],
 "data":[{"post":"\u00e5\u00a4\u009c http://youtu.be/abcdefghijk?t=10"}]},
 {"timestamp":1699800000,"data":[{"post":"https://www.youtube.com/watch?v=abcdefghijk😢"}]}
 ]`)
	add("posts_on_other_pages_and_profiles", `{"unrelated":[]}`)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := Parse(data.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Memo != "夜 http://youtu.be/abcdefghijk?t=10" || got[1].Memo != "https://www.youtube.com/watch?v=abcdefghijk😢" {
		t.Fatal(got)
	}
	for _, e := range got {
		if e.URL != "https://www.youtube.com/watch?v=abcdefghijk" {
			t.Fatal(e.URL)
		}
	}
}

func TestMusicLinks(t *testing.T) {
	got, err := Parse([]byte(`[{
 "timestamp":1700000000,
 "attachments":[{"data":[
 {"external_context":{"url":"https://open.spotify.com/track/song"}},
 {"external_context":{"url":"https://www.youtube.com/attribution_link?u=%2Fwatch%3Fv%3Dabcdefghijk"}}
 ]}],
 "data":[{"post":"https://open.spotify.com/track/song?si=test https://youtu.be/abcdefghijk https://itunes.apple.com/jp/album/example/id1 https://itunes.apple.com/jp/app/example/id2 https://youtu.be/12345678901"}]
 }]`))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://open.spotify.com/track/song", "https://www.youtube.com/attribution_link?u=%2Fwatch%3Fv%3Dabcdefghijk", "https://itunes.apple.com/jp/album/example/id1", "https://youtu.be/12345678901"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i, e := range got {
		if e.URL != want[i] {
			t.Fatal(e.URL)
		}
	}
}
