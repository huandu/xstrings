// Copyright 2026 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"fmt"
	"testing"
)

func TestWidthGraphemes(t *testing.T) {
	runner := func(str string) string {
		return fmt.Sprint(WidthGraphemes(str))
	}

	runTestCases(t, runner, _M{
		"":       "0",
		"abc":    "3",
		"中zh英":   "6",
		"a\x00b": "2",
		"\uFFFD": "1",

		// Combining marks are absorbed into the base character.
		"e\u0301": "1",
		"\u00e9":  "1",

		// Emoji ZWJ sequences (UAX #29 GB11, UTS #51).
		"👨‍👩‍👧": "2",
		"👩‍💻":   "2",

		// Regional indicator pairs (flags).
		"🇨🇳":        "2",
		"🇨🇳🇺🇸":      "4",
		"🇺 🇸":       "5", // non-adjacent RIs separated by ASCII space must not pair
		"🇺e🇸":       "5", // non-adjacent RIs separated by ASCII letter must not pair
		"🇺 hello 🇸": "11",
		"🇺\n🇸":      "4",

		// Emoji modifier sequences (skin tones).
		"👍🏽": "2",

		// Variation selectors.
		"♀️":                "2", // U+FE0F: emoji presentation
		"♀︎":                "1", // U+FE0E: text presentation
		"⌚︎":                "1", // U+FE0E narrows a wide base (U+231A)
		"⌚\ufe0e\u094dक":                  "2", // VS15 followed by virama must not leak -1 into total
		"⌚\ufe0e\u094d⌚\ufe0e\u094d⌚\ufe0e": "1", // single virama-joined cluster ending in VS15 must not go negative
		"1️⃣":               "2", // keycap sequence

		// Mixed content.
		"a👨‍👩‍👧b": "4",
		"前缀🇨🇳后缀":  "10",
	})
}

func TestWidthGraphemesVsWidth(t *testing.T) {
	cases := []struct {
		name string
		str  string
		want int
	}{
		{"plain ASCII", "hello", 5},
		{"CJK", "中文", 4},
		{"combining mark", "e\u0301", 1},
		{"family ZWJ", "👨‍👩‍👧", 2},
		{"flag", "🇨🇳", 2},
		{"skin tone", "👍🏽", 2},
		{"VS16", "♀️", 2},
	}

	for _, tc := range cases {
		if got := WidthGraphemes(tc.str); got != tc.want {
			t.Errorf("%s: WidthGraphemes = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestWidthGraphemesEdgeCases(t *testing.T) {
	runTestCases(t, func(str string) string {
		return fmt.Sprint(WidthGraphemes(str))
	}, _M{
		// ASCII control codes contribute zero width; invalid UTF-8 bytes
		// decode to U+FFFD (width 1), consistent with RuneWidth.
		"a\x00b":       "2",
		"a\x1fb":       "2",
		"a\xffb":       "3",
		"\xff\xfe":     "2",
		"\xed\xa0\x80": "3", // UTF-8 encoded surrogate: 3 invalid bytes

		// Trailing or dangling special selectors consume no extra runes.
		"a\u200d":       "1",
		"a\ufe0f":       "1",
		"a\ufe0e":       "1",
		"\u200d":        "0",
		"\ufe0f":        "0",
		"\ufe0e":        "0",
		"a\u200d\ufe0f": "1",

		// Virama and Invisible_Stacker conjuncts (UAX #29 GB9c).
		"क\u094dष":       "2",
		"क\u094d\u200dष": "2",
		"က\u1039က":       "2",
		"ខ\u17d2ក":       "2",

		// Spacing combining marks following a base.
		"क\u0903": "2",
		"\u0903":  "0",
	})

	// The lower-bound guard for Indic virama/Mc table lookups must not exclude
	// any code point stored in those tables.
	for _, r := range []struct {
		name   string
		ranges []widthRange
	}{
		{"iscViramaRanges", iscViramaRanges},
		{"categoryMCRanges", categoryMCRanges},
	} {
		if got := r.ranges[0].first; got < minIndicCombiningRune {
			t.Errorf("%s starts at U+%04X, below minIndicCombiningRune U+%04X", r.name, got, minIndicCombiningRune)
		}
	}
}
