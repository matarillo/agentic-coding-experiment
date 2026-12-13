package metadata

import (
	"encoding/csv"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestReview(t *testing.T) {
	for _, tt := range []struct {
		source, channel string
		want            []string
	}{
		{"[Alexandros] - ワタリドリ (MV)", "[Alexandros]", nil},
		{"yama 『麻痺』MV", "yama", nil},
		{"Toploader - Dancing in the Moonlight (Official Video)", "ToploaderVEVO", nil},
		{"Dancing in the Moonlight", "Toploader - Topic", nil},
		{"TVアニメ『ヒストリエ』ティザーPV", "アニメ公式", []string{ReasonNotSong, ReasonLabel}},
		{"この高鳴りをなんと呼ぶ - 忘れらんねえよ ［OFFICIAL MUSIC VIDEO］", "忘れらんねえよ", []string{ReasonReversed, ReasonNoise}},
		{"スピッツ / ときめきpart1", "スピッツ", []string{ReasonReversed}},
		{"Official髭男dism - Same Blue [Official Video]", "Official髭男dism", nil},
		{"Ed Sheeran - Thinking Out Loud (Official Music Video)", "Ed Sheeran", nil},
		{"渚　　コトリンゴ", "kotringo", []string{ReasonSplit, ReasonChannel}},
		{"\"I Don't Want to Wait\" by Paula Cole", "PaulaColeVEVO", []string{ReasonSplit, ReasonChannel}},
		{"TELL ME WHY (2026 Re-recording)", "PENPALS", []string{ReasonSplit}},
		{"ギリギリchop / B'z (cover)", "Maki Oyama", []string{ReasonCover}},
		{"In My Life", "Mateus Asato", []string{ReasonChannel}},
		{"真矢(LUNA SEA)  厳選ドラムソロ集【1991 - 2013】", "真矢", []string{ReasonMulti}},
	} {
		t.Run(tt.source, func(t *testing.T) {
			info := parse(tt.source, tt.channel)
			if !slices.Equal(info.Review, tt.want) {
				t.Errorf("got %q (song %q, artist %q), want %q", info.Review, info.Title, info.Artist, tt.want)
			}
		})
	}
}

// TestLocalRecheck compares Review with a hand-checked CSV, e.g. data/musiclog-recheck.csv.
// The CSV has no channel names, so channel-based reasons are not measured.
func TestLocalRecheck(t *testing.T) {
	path := os.Getenv("MUSICLOG_RECHECK")
	if path == "" {
		t.Skip("MUSICLOG_RECHECK is not set")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	col := map[string]int{}
	for i, name := range rows[0] {
		col[strings.TrimPrefix(name, "\ufeff")] = i
	}
	flagged, total := map[string]int{}, map[string]int{}
	for _, row := range rows[1:] {
		source := row[col["取得元の動画タイトル"]]
		if source == "" {
			continue
		}
		// Rows guessed from the registered name show the channel as the current artist.
		channel := ""
		if strings.Contains(row[col["推定方法"]], "登録名") {
			channel = row[col["現在_アーティスト"]]
		}
		guess := parse(source, channel)
		level := row[col["確信度"]] + " " + row[col["確認ポイント"]]
		total[level]++
		if len(guess.Review) > 0 {
			flagged[level]++
			if strings.HasPrefix(level, "高") {
				t.Logf("flagged %s: %s %q", level, source, guess.Review)
			}
		} else if strings.HasPrefix(level, "低") {
			t.Logf("missed %s: %s", level, source)
		}
	}
	levels := make([]string, 0, len(total))
	for level := range total {
		levels = append(levels, level)
	}
	slices.Sort(levels)
	for _, level := range levels {
		t.Logf("%-24s %3d / %3d", level, flagged[level], total[level])
	}
}
