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

		"中":       "2",
		"，。":      "4",
		"😀":       "2",
		"\u0301a": "2",

		// U+FFFD is the same rune as the one used to mark invalid bytes,
		// therefore its width is zero as well.
		"\uFFFD": "0",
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

		// Boundaries of the width table.
		"\x00":   "0",
		"\x1f":   "0",
		"\x20":   "1",
		"\x7f":   "0",
		"\u0085": "0",
		"\u009f": "0",
		"\u00a0": "1",
		"\u1fff": "1",
		"\u2000": "2",
		"\u3000": "2",
		"\uff60": "2",
		"\uff61": "1",
		"\uff9f": "1",
		"\uffa0": "2",
		"\uffe6": "2",
		"😀":      "2",
		"\u0301": "1",

		// RuneError is treated as a zero width rune.
		"\uFFFD": "0",

		// NOTE: RuneWidth follows Unicode for control codes (Cc), while
		// PHP's mb_strwidth reports 1 for DEL and C1. It also reports
		// 1 for "\u2018". The values asserted here are xstrings' Unicode-
		// based and backward-compatible behavior.
		"\u2018": "2",
	})
}

func TestRuneWidthControlCodes(t *testing.T) {
	// All Unicode control codes (General_Category=Cc) have zero width.
	// PHP's mb_strwidth gives DEL and C1 width 1, which is less correct.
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
	// therefore zero width, like control codes and utf8.RuneError.
	for _, r := range []rune{-100, -1, 0xD800, 0xDBFF, 0xDC00, 0xDFFF, unicode.MaxRune + 1} {
		if got := RuneWidth(r); got != 0 {
			t.Errorf("RuneWidth(%d) = %d, want 0", r, got)
		}
	}

	// Valid runes next to the invalid ranges keep their width.
	if got := RuneWidth(0xD7FF); got != 2 {
		t.Errorf("RuneWidth(U+D7FF) = %d, want 2", got)
	}
	if got := RuneWidth(0xE000); got != 2 {
		t.Errorf("RuneWidth(U+E000) = %d, want 2", got)
	}
	if got := RuneWidth(unicode.MaxRune); got != 2 {
		t.Errorf("RuneWidth(unicode.MaxRune) = %d, want 2", got)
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

func TestRuneWidthFormatCharacters(t *testing.T) {
	// Unicode format characters (General_Category=Cf) such as the zero
	// width space, ZWNJ, ZWJ, word joiner and BOM have no visible glyph
	// of their own, so they must not advance the column. The soft hyphen
	// is the exception: it can render as a hyphen, so it keeps width 1.
	for _, r := range []rune{'\u200b', '\u200c', '\u200d', '\u200e', '\u200f', '\u2060', '\ufeff'} {
		if got := RuneWidth(r); got != 0 {
			t.Errorf("RuneWidth(%U) = %d, want 0", r, got)
		}
	}
	if got := Width("a\u200db"); got != 2 {
		t.Errorf("Width(a+ZWJ+b) = %d, want 2", got)
	}
	if got := RuneWidth('\u00ad'); got != 1 {
		t.Errorf("RuneWidth(U+00AD soft hyphen) = %d, want 1", got)
	}
}
