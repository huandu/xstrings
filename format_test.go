// Copyright 2015 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"strconv"
	"strings"
	"testing"
)

func TestExpandTabs(t *testing.T) {
	runner := func(str string) (result string) {
		defer func() {
			if e := recover(); e != nil {
				result = e.(string)
			}
		}()

		input := strings.Split(str, separator)
		n, _ := strconv.Atoi(input[1])
		return ExpandTabs(input[0], n)
	}

	runTestCases(t, runner, _M{
		sep("a\tbc\tdef\tghij\tk", "4"): "a   bc  def ghij    k",
		sep("abcdefg\thij\nk\tl", "4"):  "abcdefg hij\nk   l",
		sep("z中\t文\tw", "4"):            "z中 文  w",
		sep("abcdef", "4"):              "abcdef",
		sep("", "4"):                    "",
		sep("中\xff\nword", "4"):         "中\xff\nword",
		sep("\t\xffx", "4"):             "    \xffx",
		sep("\xff\t\xfe", "4"):          "\xff   \xfe", // U+FFFD has width 1
		sep("\t\uFFFD", "4"):            "    \uFFFD",

		sep("abc\td\tef\tghij\nk\tl", "3"): "abc   d  ef ghij\nk  l",
		sep("abc\td\tef\tghij\nk\tl", "1"): "abc d ef ghij\nk l",

		// A tab is expanded to at least one space, even at column 0.
		sep("\t", "4"):   "    ",
		sep("\t", "1"):   " ",
		sep("\t\t", "3"): "      ",

		// Trailing tabs and tabs after a newline are expanded as usual.
		sep("a\t", "4"):    "a   ",
		sep("\n\t", "4"):   "\n    ",
		sep("\n\n\t", "2"): "\n\n  ",

		// A wide rune occupies two columns.
		sep("中\t", "4"):   "中  ",
		sep("a中\tb", "4"): "a中 b",

		sep("x\ty\tz", "8"): "x       y       z",

		// NOTE: only '\n' resets the column, as documented. Python's
		// str.expandtabs resets it on '\r' too.
		sep("a\rb\tc", "4"): "a\rb  c",

		sep("abc", "0"):  "tab size must be positive",
		sep("abc", "-1"): "tab size must be positive",
	})
}

func TestExpandTabsLongString(t *testing.T) {
	// A long input makes allocBuffer clamp its initial capacity.
	str := strings.Repeat("a", 600) + "\t" + strings.Repeat("中", 600) + "\t"
	want := strings.Repeat("a", 600) + "    " + strings.Repeat("中", 600) + "    "

	if got := ExpandTabs(str, 4); got != want {
		t.Fatalf("ExpandTabs(long string, 4) = %q, want %q", got, want)
	}
}

func TestLeftJustify(t *testing.T) {
	runner := func(str string) string {
		input := strings.Split(str, separator)
		n, _ := strconv.Atoi(input[1])
		return LeftJustify(input[0], n, input[2])
	}

	runTestCases(t, runner, _M{
		sep("hello", "4", " "):    "hello",
		sep("hello", "10", " "):   "hello     ",
		sep("hello", "10", "123"): "hello12312",

		sep("hello中文test", "4", " "):    "hello中文test",
		sep("hello中文test", "12", " "):   "hello中文test ",
		sep("hello中文test", "18", "测试！"): "hello中文test测试！测试！测",

		sep("hello中文test", "0", "123"): "hello中文test",
		sep("hello中文test", "18", ""):   "hello中文test",

		// Length is measured in runes, pad in runes as well.
		sep("", "5", "ab"):    "ababa",
		sep("abc", "3", "x"):  "abc",
		sep("abc", "-1", "x"): "abc",
		sep("中文", "4", "-"):   "中文--",
		sep("中文", "4", "中文"):  "中文中文",
		sep("a", "5", "中文"):   "a中文中文",
		sep("a", "3", "中文"):   "a中文",

		// A pad string is cut in the middle of its runes when needed.
		sep("a", "2", "中文"): "a中",

		// Invalid UTF-8 bytes in the pad are preserved.
		sep("a", "2", "\xffx"):  "a\xff",
		sep("a", "3", "x\xffy"): "ax\xff",
	})
}

func TestRightJustify(t *testing.T) {
	runner := func(str string) string {
		input := strings.Split(str, separator)
		n, _ := strconv.Atoi(input[1])
		return RightJustify(input[0], n, input[2])
	}

	runTestCases(t, runner, _M{
		sep("hello", "4", " "):    "hello",
		sep("hello", "10", " "):   "     hello",
		sep("hello", "10", "123"): "12312hello",

		sep("hello中文test", "4", " "):    "hello中文test",
		sep("hello中文test", "12", " "):   " hello中文test",
		sep("hello中文test", "18", "测试！"): "测试！测试！测hello中文test",

		sep("hello中文test", "0", "123"): "hello中文test",
		sep("hello中文test", "18", ""):   "hello中文test",

		sep("", "5", "ab"):   "ababa",
		sep("abc", "3", "x"): "abc",
		sep("中文", "4", "-"):  "--中文",
		sep("中文", "4", "中文"): "中文中文",
		sep("a", "5", "中文"):  "中文中文a",
		sep("a", "3", "中文"):  "中文a",
		sep("a", "2", "中文"):  "中a",

		// Invalid UTF-8 bytes in the pad are preserved.
		sep("a", "2", "\xffx"): "\xffa",
	})
}

func TestCenter(t *testing.T) {
	runner := func(str string) string {
		input := strings.Split(str, separator)
		n, _ := strconv.Atoi(input[1])
		return Center(input[0], n, input[2])
	}

	runTestCases(t, runner, _M{
		sep("hello", "4", " "):    "hello",
		sep("hello", "10", " "):   "  hello   ",
		sep("hello", "10", "123"): "12hello123",

		sep("hello中文test", "4", " "):    "hello中文test",
		sep("hello中文test", "12", " "):   "hello中文test ",
		sep("hello中文test", "18", "测试！"): "测试！hello中文test测试！测",

		sep("hello中文test", "0", "123"): "hello中文test",
		sep("hello中文test", "18", ""):   "hello中文test",

		sep("", "5", "ab"):   "ababa",
		sep("abc", "3", "x"): "abc",
		sep("中文", "4", "-"):  "-中文-",
		sep("中文", "4", "中文"): "中中文中",
		sep("a", "5", "中文"):  "中文a中文",
		sep("a", "3", "中文"):  "中a中",
		sep("a", "2", "中文"):  "a中",

		// No padding is added when there is no room for it.
		sep("x", "0", "y"): "x",
		sep("x", "1", "y"): "x",

		// Invalid UTF-8 bytes in the pad are preserved.
		sep("a", "2", "\xffx"):  "a\xff",
		sep("a", "4", "x\xffy"): "xax\xff",
	})
}

func TestJustifyOverflowPanic(t *testing.T) {
	funcs := []struct {
		name string
		fn   func(string, int, string) string
	}{
		{"LeftJustify", LeftJustify},
		{"RightJustify", RightJustify},
		{"Center", Center},
	}

	checkPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			r := recover()
			if r == nil {
				t.Errorf("%s did not panic", name)
			} else if r != "xstrings: padding length causes overflow" {
				t.Errorf("%s panicked with %v, want overflow message", name, r)
			}
		}()
		fn()
	}

	for _, f := range funcs {
		for _, pad := range []string{"x", "ab", "中文"} {
			checkPanic(f.name+"(maxInt)", func() { _ = f.fn("a", maxInt, pad) })
			checkPanic(f.name+"(long str, maxInt)", func() { _ = f.fn(strings.Repeat("a", 5), maxInt, pad) })
		}
	}

	// Both overflow branches in growPadBuffer.
	checkPanic("growPadBuffer strLen overflow", func() {
		var b stringBuilder
		growPadBuffer(&b, maxInt, 1, 1, 1)
	})
	checkPanic("growPadBuffer repeats overflow", func() {
		var b stringBuilder
		growPadBuffer(&b, 0, 2, 1, maxInt)
	})
}

func TestJustifyLargeLength(t *testing.T) {
	// A length far above bufferMaxInitGrowSize exercises the capped initial
	// Grow without overflowing the size calculation.
	const length = 100000
	pad := "ab"
	padPart := strings.Repeat(pad, (length-1)/2) + "a"
	wantRight := padPart + "a"
	wantLeft := "a" + padPart
	if got := RightJustify("a", length, pad); got != wantRight {
		t.Errorf("RightJustify(\"a\", %d, %q) length = %d, want %d", length, pad, Len(got), Len(wantRight))
	}
	if got := LeftJustify("a", length, pad); got != wantLeft {
		t.Errorf("LeftJustify(\"a\", %d, %q) length = %d, want %d", length, pad, Len(got), Len(wantLeft))
	}

	// A multi-byte pad with one rune needs 3x as many bytes as runes.
	wantCenter := strings.Repeat("中", (length-1)/2) + "a" + strings.Repeat("中", length/2)
	got := Center("a", length, "中")
	if got != wantCenter {
		t.Errorf("Center(\"a\", %d, \"中\") = %q, want %q", length, got, wantCenter)
	}
	if wantBytes := 1 + (length-1)*3; Len(got) != length || len(got) != wantBytes {
		t.Errorf("Center(\"a\", %d, \"中\") length = %d runes / %d bytes, want %d runes / %d bytes",
			length, Len(got), len(got), length, wantBytes)
	}
}

func BenchmarkExpandTabs(b *testing.B) {
	for _, c := range []struct {
		name  string
		input string
	}{
		{"short_no_tabs", "a short ASCII line"},
		{"ascii_no_tabs", strings.Repeat("a", 1024)},
		{"wide_no_tabs", strings.Repeat("中🌿", 256)},
		{"late_tab", strings.Repeat("a", 1024) + "\t"},
		{"many_tabs", "a\tb\tc\td\te\tf"},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				ExpandTabs(c.input, 4)
			}
		})
	}
}
