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
		"🇨🇳":   "2",
		"🇨🇳🇺🇸": "4",

		// Emoji modifier sequences (skin tones).
		"👍🏽": "2",

		// Variation selectors.
		"♀️":  "2", // U+FE0F: emoji presentation
		"♀︎":  "1", // U+FE0E: text presentation
		"1️⃣": "2", // keycap sequence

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
