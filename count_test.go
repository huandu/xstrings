// Copyright 2015 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"fmt"
	"testing"
	"unicode"
)

func TestLen(t *testing.T) {
	runner := func(str string) string {
		return fmt.Sprint(Len(str))
	}

	runTestCases(t, runner, _M{
		"abcdef":    "6",
		"中文":        "2",
		"中yin文hun排": "9",
		"":          "0",

		// Every invalid byte is counted as one rune.
		"\xff\xfe": "2",
		"a\xffb":   "3",

		// A rune and a following combining mark are two runes.
		"e\u0301": "2",

		"\uFFFD": "1",
		"😀a":     "2",
	})
}

func TestWordCount(t *testing.T) {
	runner := func(str string) string {
		return fmt.Sprint(WordCount(str))
	}

	runTestCases(t, runner, _M{
		"one word: λ":             "3",
		"中文":                      "0",
		"你好，sekai！":               "1",
		"oh, it's super-fancy!!a": "4",
		"":                        "0",
		"-":                       "0",
		"it's-'s":                 "1",

		// A word may contain but not start with "'" or "-".
		"'":      "0",
		"''a''":  "1",
		"a-b":    "1",
		"a--b":   "1",
		"-a-":    "1",
		"don't":  "1",
		"you're": "1",

		// Numbers are not alphabetic, so they act as word separators.
		"123":       "0",
		"abc123def": "2",
		"a1b":       "2",

		// Underscore is not alphabetic either.
		"a_b": "2",

		// CJK ideographs are not words, but most other non-ASCII letters are.
		"中文abc":   "1",
		"こんにちは":   "1",
		"한국어":     "1",
		"ＡＢＣ":     "1",
		"Привет":  "1",
		"\uFFFD":  "0",
		"\xffabc": "1",

		// A combining mark is not a letter, so it breaks a word.
		"e\u0301x": "2",

		// Boundaries of the CJK ranges which are not treated as words.
		"\u3400":     "0",
		"\u4d85":     "0",
		"\u4e00":     "0",
		"\u9fcc":     "0",
		"\U00020000": "0",
		"\U0002b81d": "0",

		// CJK ideographs assigned after the original hard-coded ranges.
		"\u4d86":     "0",
		"\u9fcd":     "0",
		"\U0002ceb0": "0",
	})
}

func TestWidth(t *testing.T) {
	runner := func(str string) string {
		return fmt.Sprint(Width(str))
	}

	runTestCases(t, runner, _M{
		"abcd\t0123\n7890": "12",
		"中zh英eng文混排":       "15",
		"":                 "0",

		// Control runes have zero width.
		"a\x00b":  "2",
		"a\nb\tc": "3",

		"中":        "2",
		"，。":       "4",
		"😀":        "2",
		"e\u0301":  "1", // combining mark is zero width
		"a\u200db": "2", // zero width joiner
		"\uFFFD":   "1", // replacement character renders as a glyph
	})
}

func TestRuneWidth(t *testing.T) {
	runner := func(str string) string {
		return fmt.Sprint(RuneWidth([]rune(str)[0]))
	}

	runTestCases(t, runner, _M{
		"a":    "1",
		"中":    "2",
		"\x11": "0",

		// Boundaries of control codes and printable ASCII.
		"\x00":   "0",
		"\x1f":   "0",
		"\x20":   "1",
		"\x7e":   "1",
		"\x7f":   "0",
		"\u0085": "0",
		"\u009f": "0",
		"\u00a0": "1",

		// Zero-width classes: Mn, Me, Cf, Zl, Zp and Default_Ignorable.
		"\u0301":     "0", // Mn: nonspacing combining mark
		"\u180e":     "0", // Cf: Mongolian vowel separator
		"\u200b":     "0", // Cf: zero width space
		"\u200d":     "0", // Cf: zero width joiner
		"\u2028":     "0", // Zl: line separator
		"\u2029":     "0", // Zp: paragraph separator
		"\u202a":     "0", // Cf: left-to-right embedding
		"\u2060":     "0", // Cf: word joiner
		"\u20dd":     "0", // Me: enclosing mark
		"\ufe0f":     "0", // Mn: variation selector-16
		"\ufeff":     "0", // Cf: BOM / zero width no-break space
		"\uffa0":     "0", // Default_Ignorable: halfwidth hangul filler
		"\U0001bca0": "0", // Cf: shorthand format control

		// Characters with mandatory visible display keep nonzero width.
		"\u00ad":     "1", // Cf: soft hyphen
		"\u0600":     "1", // Cf: Prepended_Concatenation_Mark
		"\u070f":     "1", // Cf: Prepended_Concatenation_Mark
		"\U000110bd": "1", // Cf: Prepended_Concatenation_Mark

		// Wide and ambiguous characters.
		"\u2000":     "1", // EAW=A (ambiguous, defaults to narrow)
		"\u2018":     "1", // EAW=A
		"\u3000":     "2", // EAW=W: ideographic space
		"\uff60":     "2", // EAW=F: fullwidth right white parenthesis
		"\uff61":     "1", // EAW=H: halfwidth katakana
		"\uff9f":     "1", // EAW=H
		"\uffe6":     "2", // EAW=F: fullwidth cent sign
		"\ufffd":     "1", // replacement character
		"😀":          "2", // EAW=W: emoji
		"\U0001f1e6": "2", // regional indicator
		"\U0001f3fb": "2", // standalone emoji modifier
	})
}

func TestRuneWidthControlCodes(t *testing.T) {
	// All Unicode control codes (General_Category=Cc) have zero width.
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if unicode.IsControl(r) && RuneWidth(r) != 0 {
			t.Errorf("RuneWidth(%U) = %d, want 0", r, RuneWidth(r))
		}
	}

	if got := RuneWidth('\u00a0'); got != 1 {
		t.Errorf("RuneWidth(U+00A0) = %d, want 1", got)
	}
}

func TestRuneWidthInvalidRunes(t *testing.T) {
	// Values that are not valid Unicode scalar values have no glyph and
	// therefore zero width.
	for _, r := range []rune{-100, -1, 0xD800, 0xDBFF, 0xDC00, 0xDFFF, unicode.MaxRune + 1} {
		if got := RuneWidth(r); got != 0 {
			t.Errorf("RuneWidth(%d) = %d, want 0", r, got)
		}
	}

	// Valid runes next to the invalid ranges follow the Unicode width tables.
	if got := RuneWidth(0xD7FF); got != 0 {
		t.Errorf("RuneWidth(U+D7FF) = %d, want 0", got)
	}
	if got := RuneWidth(0xE000); got != 1 {
		t.Errorf("RuneWidth(U+E000) = %d, want 1", got)
	}
	if got := RuneWidth(unicode.MaxRune); got != 1 {
		t.Errorf("RuneWidth(U+10FFFF) = %d, want 1", got)
	}
}

func TestRuneWidthTables(t *testing.T) {
	// Verify generated tables are sorted and non-overlapping so binary search is valid.
	for _, tbl := range []struct {
		name   string
		ranges []widthRange
	}{
		{"zeroWidthRanges", zeroWidthRanges},
		{"wideEastAsianRanges", wideEastAsianRanges},
	} {
		for i, r := range tbl.ranges {
			if r.first > r.last {
				t.Errorf("%s[%d]: first %U > last %U", tbl.name, i, r.first, r.last)
			}
			if i > 0 && tbl.ranges[i-1].last >= r.first {
				t.Errorf("%s[%d]: overlaps previous range", tbl.name, i)
			}
		}
	}

	// Zero-width and wide tables must not overlap.
	for _, r := range zeroWidthRanges {
		if inWidthRanges(r.first, wideEastAsianRanges) || inWidthRanges(r.last, wideEastAsianRanges) {
			t.Errorf("zero-width range %U..%U overlaps wide ranges", r.first, r.last)
		}
	}
}

func TestLatin1WordLetters(t *testing.T) {
	for r := rune(0); r <= unicode.MaxLatin1; r++ {
		want := unicode.IsLetter(r) && !unicode.Is(unicode.Han, r)
		if got := isAlphabet(r); got != want {
			t.Errorf("isAlphabet(%U) = %v, want %v", r, got, want)
		}
	}
}

func BenchmarkWordCount(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"English", "It's a five-minute walk to the station. Take the next train to the city center, then change at Park Road."},
		{"Mixed", "Café des Arts, 12 rue de l'Église. 東京駅から徒歩5分。 Open Monday-Friday, 9 am to 5 pm."},
		{"Han", "春眠不觉晓，处处闻啼鸟。夜来风雨声，花落知多少。"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.SetBytes(int64(len(tc.text)))
			for i := 0; i < b.N; i++ {
				WordCount(tc.text)
			}
		})
	}
}
