// Copyright 2026 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"strings"
	"testing"
)

var widthBenchInputs = []struct {
	name string
	s    string
}{
	{"ASCII_1K", strings.Repeat("Hello, World! 1234567890 ", 40)},
	{"CJK_1K", strings.Repeat("中文测试字符串ABCDEFGH", 40)},
	{"PlainWithCombining_1K", strings.Repeat("caf\u0301 re\u0301sume\u0301 na\u00efve 中文", 30)},
	{"EmojiComplex_1K", strings.Repeat("👨‍👩‍👧👨🏽‍👩‍👧‍👦🇨🇳1️⃣♀️ ", 40)},
}

func BenchmarkWidth(b *testing.B) {
	for _, tc := range widthBenchInputs {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				widthBenchSink = Width(tc.s)
			}
		})
	}
}

func BenchmarkWidthGraphemes(b *testing.B) {
	for _, tc := range widthBenchInputs {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				widthBenchSink = WidthGraphemes(tc.s)
			}
		})
	}
}

var widthBenchSink int
