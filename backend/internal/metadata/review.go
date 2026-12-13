package metadata

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Review reasons explain why a rule-based guess should be checked by Claude Code.
// The codes are written to request files, so keep them stable.
const (
	ReasonNotSong  = "not_song" // trailer, lecture, reaction or other non-song video
	ReasonCover    = "cover"    // performer may differ from the original artist
	ReasonMulti    = "multi"    // medley, live set or several songs
	ReasonSplit    = "split"    // separators or brackets left the split uncertain
	ReasonReversed = "reversed" // the song side matches the channel name
	ReasonLabel    = "label"    // the artist looks like a label or description, or a tie-in work may be mistaken for it
	ReasonNoise    = "noise"    // the song title keeps video annotations
	ReasonChannel  = "channel"  // the artist comes only from an uploader's channel
)

var (
	notSong = regexp.MustCompile(`(?i)(^|[^a-z])(pv|teaser|trailer|reaction|react|tutorial|lesson|interview|documentary|unboxing|review|repair|how to|making of|behind the scenes|challenge|prank|shorts)([^a-z]|$)|予告|ティザー|告知|特報|講座|解説|インタビュー|舞台挨拶|レッスン|修理|弾き方|叩き方|使用方法|ニュース|実況|開封|メイキング|ドキュメンタリー|番組|公演完売|お知らせ|重大発表|チャレンジ`)
	cover   = regexp.MustCompile(`(?i)(^|[^a-z])(cover|covered|covering|plays?|played|drum cam|playthrough|mashup|parody|tribute|recreate)([^a-z]|$)|カバー|てみた`)
	multi   = regexp.MustCompile(`(?i)(^|[^a-z])(medley|full album|best of|nonstop|dj mix|lp|ep|tour|concert|tiny desk|digest)([^a-z]|$)|メドレー|アルバム|ソロ集|曲集|全曲|作業用|ベスト|まとめ|ツアー|公演|コンサート|数珠つなぎ`)
	tieIn   = regexp.MustCompile(`(^|[^A-Za-z])(OP|ED|CM|BGM)([^A-Za-z]|$)|オープニング|エンディング|主題歌|挿入歌`)
	by      = regexp.MustCompile(`(?i)(^|[^a-z])(by|performed by|featuring)([^a-z]|$)|by[^a-z\s]`)
	noise   = regexp.MustCompile(`(?i)(^|[^a-z])(official|music video|mv|pv|lyrics?|lyric video|audio|full ver|hd|hq|4k)([^a-z]|$)|歌詞|公式|映像`)
	marker  = regexp.MustCompile(`(?i)(^|[^a-z])(mv|pv|music video|lyric video|official video|official channel)([^a-z]|$)|公式`)
	works   = regexp.MustCompile(`^(tv|テレビ|劇場版)?(アニメ|映画|ゲーム|ドラマ|ファミコン|ミュージカル)`)
	pipes   = regexp.MustCompile(`[|｜#＃]`)
	gap     = regexp.MustCompile(`　|\s{2,}`)
)

var pairs = map[rune]rune{'(': ')', '（': '）', '[': ']', '［': '］', '【': '】', '「': '」', '『': '』', '〈': '〉', '《': '》', '｢': '｣'}

// Review lists reasons to doubt a song and artist guessed from a video title.
// An empty channel means it is unknown, as for records saved before channels were kept.
func Review(source, channel, song, artist string) []string {
	var reasons []string
	add := func(ok bool, reason string) {
		if ok {
			reasons = append(reasons, reason)
		}
	}
	topic := strings.HasSuffix(channel, " - Topic")
	channel = strings.TrimSuffix(channel, " - Topic")
	add(notSong.MatchString(source), ReasonNotSong)
	add(cover.MatchString(source), ReasonCover)
	add(multi.MatchString(source), ReasonMulti)
	add(unbalanced(song) || unbalanced(artist) || pipes.MatchString(source) || by.MatchString(source) || ambiguous(source), ReasonSplit)
	add(channel != "" && !topic && contains(song, channel) && !contains(artist, channel) && !contains(channel, artist), ReasonReversed)
	add(labelled(artist) || tieIn.MatchString(source), ReasonLabel)
	add(noise.MatchString(song) || strings.ContainsAny(song, "【】|｜"), ReasonNoise)
	// Topic channels are generated from the release metadata and name the artist reliably.
	add(!topic && artist != "" && !contains(source, artist) && (channel == "" || simplify(artist) == simplify(channel)), ReasonChannel)
	return reasons
}

func labelled(artist string) bool {
	// A name wholly in brackets, such as [Alexandros], is still a name.
	inner := strings.TrimSuffix(strings.TrimPrefix(artist, "["), "]")
	return works.MatchString(simplify(artist)) || strings.ContainsAny(inner, "【】[]［］|｜") ||
		marker.MatchString(artist) || len([]rune(artist)) > 40
}

// ambiguous reports titles whose split is unclear: two or more than three separators
// remain, or none at all while wide spaces suggest a name and a title side by side.
func ambiguous(source string) bool {
	if _, _, ok := quotedSong(source); ok {
		return false
	}
	clean := strings.TrimSpace(suffix.ReplaceAllString(strings.TrimSpace(source), ""))
	seps := separators(clean)
	return len(seps) == 2 || len(seps) > 3 || (len(seps) == 0 && gap.MatchString(clean))
}

func unbalanced(s string) bool {
	closers := map[rune]rune{}
	for open, close := range pairs {
		closers[close] = open
	}
	var stack []rune
	for _, r := range s {
		if close, ok := pairs[r]; ok {
			stack = append(stack, close)
		} else if _, ok := closers[r]; ok {
			if len(stack) == 0 || stack[len(stack)-1] != r {
				return true
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) > 0
}

func contains(s, sub string) bool {
	sub = simplify(sub)
	return sub != "" && strings.Contains(simplify(s), sub)
}

// simplify compares names regardless of width, case, spacing and punctuation.
func simplify(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}, strings.ToLower(norm.NFKC.String(s)))
}
