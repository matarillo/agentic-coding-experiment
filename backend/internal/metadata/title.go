package metadata

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const dashes = "-－‐‑‒–—―−﹣"
const slashes = "/／"

var suffix = regexp.MustCompile(`(?i)\s*[（(【\[][^）)】\]]*(official|music video|mv|lyrics|audio|公式)[^）)】\]]*[）)】\]]\s*$`)
var quotes = map[rune]rune{'「': '」', '『': '』', '〈': '〉', '《': '》', '“': '”', '"': '"', '＂': '＂', '｢': '｣', '【': '】'}

func parse(title, author string) Info {
	info := guess(title, author)
	info.Channel = author
	info.Review = Review(title, author, info.Title, info.Artist)
	return info
}

func guess(title, author string) Info {
	clean := strings.TrimSpace(title)
	info := Info{Source: title, Artist: strings.TrimSuffix(author, " - Topic")}
	if artist, song, ok := quotedSong(clean); ok {
		if artist != "" {
			info.Artist = artist
		}
		info.Title = song
		return info
	}
	clean = strings.TrimSpace(suffix.ReplaceAllString(clean, ""))
	info.Title = clean
	if artist, song, ok := splitSong(clean); ok {
		info.Artist, info.Title = artist, song
	}
	return info
}

func quotedSong(s string) (string, string, bool) {
	for i, open := range s {
		close, ok := quotes[open]
		if !ok {
			continue
		}
		// A leading 【MV】 or trailing 【公式】 is a label, not the song.
		if open == '【' && (i == 0 || suffix.MatchString(s[i:])) {
			continue
		}
		start := i + len(string(open))
		depth := 1
		for j, c := range s[start:] {
			if c == close {
				depth--
			} else if c == open {
				depth++
			}
			if depth != 0 {
				continue
			}
			song := strings.TrimSpace(s[start : start+j])
			if song != "" {
				artist := strings.TrimRightFunc(s[:i], func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(dashes+slashes, r) })
				return artist, song, true
			}
			break
		}
	}
	return "", "", false
}

type separator struct {
	start, end int
	slash      bool
}

func separators(s string) []separator {
	var all, spaced []separator
	for i, r := range s {
		if !strings.ContainsRune(dashes+slashes, r) {
			continue
		}
		sep := separator{i, i + len(string(r)), strings.ContainsRune(slashes, r)}
		if i == 0 || sep.end == len(s) {
			continue
		}
		all = append(all, sep)
		before, _ := utf8.DecodeLastRuneInString(s[:i])
		after, _ := utf8.DecodeRuneInString(s[sep.end:])
		if unicode.IsSpace(before) || unicode.IsSpace(after) {
			spaced = append(spaced, sep)
		}
	}
	// Bilingual pairs may use compact Japanese separators and spaced English ones.
	if len(all) == 3 && all[0].slash == all[2].slash && all[0].slash != all[1].slash &&
		hasJapanese(s[:all[1].start]) != hasJapanese(s[all[1].end:]) {
		return all
	}
	// Prefer explicit spacing so names such as K-POP and AC/DC survive.
	if len(spaced) > 0 {
		return spaced
	}
	return all
}

func hasJapanese(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) })
}

func splitSong(s string) (string, string, bool) {
	seps := separators(s)
	if len(seps) == 0 {
		return "", "", false
	}
	sep := seps[0]
	left, right := s[:sep.start], s[sep.end:]
	// Two adjacent artist/title pairs, possibly in either language order.
	if len(seps) == 3 {
		mid, last := seps[1], seps[2]
		firstJP, secondJP := hasJapanese(s[:mid.start]), hasJapanese(s[mid.end:])
		if firstJP && !secondJP {
			right = s[sep.end:mid.start]
		} else if secondJP && !firstJP {
			sep = last
			left, right = s[mid.end:last.start], s[last.end:]
		}
	}
	artist, song := strings.TrimSpace(left), strings.TrimSpace(right)
	if sep.slash {
		artist, song = song, artist
	}
	return artist, song, artist != "" && song != ""
}
