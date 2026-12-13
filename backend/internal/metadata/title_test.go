package metadata

import "testing"

func TestParseSong(t *testing.T) {
	for _, tt := range []struct{ source, artist, song string }{
		{"ん・フェニ「ラウドおじいちゃん」Music Video", "ん・フェニ", "ラウドおじいちゃん"},
		{"レキシ -「GOEMON feat. ビッグ門左衛門 (三浦大知)」 Music Video (YouTube ver.)", "レキシ", "GOEMON feat. ビッグ門左衛門 (三浦大知)"},
		{"紫 今 - ウワサのあの子 / Mulasaki Ima - That Classmate (MUSIC VIDEO)", "紫 今", "ウワサのあの子"},
		{"紫 今－ウワサのあの子 / Mulasaki Ima - That Classmate", "紫 今", "ウワサのあの子"},
		{"青のすみか / キタニタツヤ - Where Our Blue Is / Tatsuya Kitani", "キタニタツヤ", "青のすみか"},
		{"Where Our Blue Is ／ Tatsuya Kitani ― 青のすみか ／ キタニタツヤ", "キタニタツヤ", "青のすみか"},
		{"BAND-MAID　－　『空「夜」 / 朝』 Live", "BAND-MAID", "空「夜」 / 朝"},
		{"バンド「朝「昼」夜」Music Video", "バンド", "朝「昼」夜"},
		{"「帰り道」ライブ", "配信者", "帰り道"},
		{"春／青空楽団", "青空楽団", "春"},
		{"春/青空楽団", "青空楽団", "春"},
		{"青空楽団-春", "青空楽団", "春"},
		{"青空楽団－春", "青空楽団", "春"},
		{"青空楽団―春", "青空楽団", "春"},
		{"青空楽団 — 春", "青空楽団", "春"},
		{"BAND-MAID - 春 (Official Video)", "BAND-MAID", "春"},
		{"青空楽団 - 春 【公式MV】", "青空楽団", "春"},
		{"帰り道 [Audio]", "配信者", "帰り道"},
	} {
		t.Run(tt.source, func(t *testing.T) {
			got := parse(tt.source, "配信者 - Topic")
			if got.Artist != tt.artist || got.Title != tt.song || got.Source != tt.source {
				t.Errorf("got %+v, want artist %q, song %q", got, tt.artist, tt.song)
			}
		})
	}
}
