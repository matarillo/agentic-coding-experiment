package metadata

import "testing"

func TestYoutube(t *testing.T) {
	for _, raw := range []string{"https://youtu.be/abcdefghijk?t=2", "https://music.youtube.com/watch?v=abcdefghijk", "https://youtube.com/shorts/abcdefghijk"} {
		if videoID(raw) != "abcdefghijk" {
			t.Error(raw)
		}
	}
	if videoID("https://other.com/watch?v=abcdefghijk") != "" {
		t.Error("unexpected host")
	}
	info := parse("Fujii Kaze - Matsuri (Official Video)", "Channel")
	if info.Title != "Matsuri" || info.Artist != "Fujii Kaze" {
		t.Fatal(info)
	}
}
