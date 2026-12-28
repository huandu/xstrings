// Copyright 2015 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTranslate(t *testing.T) {
	runner := func(str string) string {
		input := strings.Split(str, separator)
		return Translate(input[0], input[1], input[2])
	}

	runTestCases(t, runner, _M{
		sep("hello", "aeiou", "12345"):    "h2ll4",
		sep("hello", "aeiou", ""):         "hll",
		sep("hello", "a-z", "A-Z"):        "HELLO",
		sep("hello", "z-a", "a-z"):        "svool",
		sep("hello", "aeiou", "*"):        "h*ll*",
		sep("hello", "^l", "*"):           "**ll*",
		sep("hello", "p-z", "*"):          "hello",
		sep("hello ^ world", `\^lo`, "*"): "he*** * w*r*d",

		sep("中文字符测试", "文中谁敢试？", "123456"):  "21字符测5",
		sep("中文字符测试", "^文中谁敢试？", "123456"): "中文666试",
		sep("中文字符测试", "字-试", "0-9"):        "中90999",

		sep("h1e2l3l4o, w5o6r7l8d", "a-z,0-9", `A-Z\-a-czk-p`):       "HbEcLzLkO- WlOmRnLoD",
		sep("h1e2l3l4o, w5o6r7l8d", "a-zoh-n", "b-zakt-z"):           "t1f2x3x4k, x5k6s7x8e",
		sep("h1e2l3l4o, w5o6r7l8d", "helloa-zoh-n", "99999b-zakt-z"): "t1f2x3x4k, x5k6s7x8e",

		sep("hello", "e-", "p"):        "hpllo",
		sep("hello", "-e-", "p"):       "hpllo",
		sep("hello", "----e---", "p"):  "hpllo",
		sep("hello", "^---e----", "p"): "peppp",

		sep("hel\uFFFDlo", "\uFFFD", "H"): "helHlo",
		// A reverted pattern matches every rune but U+FFFD, so U+FFFD is
		// kept as is instead of being dropped. See #65.
		sep("hel\uFFFDlo", "^\uFFFD", "H"):   "HHH\uFFFDHH",
		sep("hel\uFFFDlo", "o-\uFFFDh", "H"): "HelHlH",

		// An empty from pattern means nothing is translated.
		sep("hello", "", "x"): "hello",
		sep("hello", "", ""):  "hello",

		sep("hello", "h", "H"):     "Hello",
		sep("a\x00b", "\x00", "X"): "aXb",

		// If no rune matches, the input is returned untouched.
		sep("a\xffb", "z", "X"): "a\xffb",

		// Intentional xstrings extension: a lone "^" matches every rune.
		sep("abc", "^", "x"): "xxx",
		sep("abc", "^", ""):  "",

		// If to is shorter than from, the last rune in to is repeated.
		sep("abcdef", "a-f", "xy"): "xyyyyy",
		sep("abc", "a-c", "x-y"):   "xyy",

		// A from range keeps its last rune when to contains single runes.
		sep("ab", "a-b", "xy"):         "xy",
		sep("ab", "a-b", "xyz"):        "xy",
		sep("abc", "a-c", "xyz"):       "xyz",
		sep("abc", "a-c", "xyzw"):      "xyz",
		sep("ab", "b-a", "xy"):         "yx",
		sep("abc", "a-bc", "xyz"):      "xyz",
		sep("abc", "ab-c", "xyz"):      "xyz",
		sep("abcdef", "a-bc-f", "xyz"): "xyzzzz",
		sep("abc", "a-c", "wx-z"):      "wxy",
		sep("abc", "a-c", "w-xy"):      "wxy",
		sep("abc", "a-c", "wx-yz"):     "wxy",
		sep("αβγ", "α-γ", "xyz"):       "xyz",
		sep("αβγ", "γ-α", "xyz"):       "zyx",
		sep("ab", "a-b", "αβ"):         "αβ",
		sep("ab", "a-b", "x\x00"):      "x\x00",
		sep("a-b", "a-b", `\-x`):       "--x",

		// Multiple from ranges are mapped one by one.
		sep("abcdef", "a-cx-z", "1-34-5"): "123def",

		// A range can be mapped to a single rune.
		sep("hello", "a-k", "λ"): "λλllo",

		// A reverted pattern uses the last rune of the to pattern only.
		sep("hello", "^e-l", "1-3"): "hell3",

		// A range may go backwards.
		sep("zyx", "z-x", "a-c"): "abc",
		sep("abc", "c-a", "1-3"): "321",
		sep("abc", "abc", "z-a"): "zyx",

		// A single rune in from is mapped to the first rune in to.
		sep("hello", "l", "123"): "he11o",

		// A range whose start and end are the same is a single rune.
		sep("abc", "a-a", "x"): "xbc",

		// A leading or trailing "-" represents itself.
		sep("a-b", "a-", "x"): "xxb",
		sep("a-b", "-a", "x"): "xxb",
		sep("a-b", "-", "x"):  "axb",

		// A trailing "-" after a range is a normal character.
		sep("abc\uFFFD", "a-c-", "x"):  "xxx\uFFFD",
		sep("abc\uFFFD", "^a-c-", "x"): "abcx",
		sep("abc", "abc", "x-y--"):     "xy-",
		sep("abc", "a-c", "z-y\\"):     "zy\\",
		sep("abc", "a-c", "x-y\\-"):    "xy-",

		// "-" can be escaped to be used as a normal character.
		sep("a-b", `\-`, "x"): "axb",

		// "\\" matches a single backslash.
		sep(`a\b`, `\\`, "x"): "axb",

		// An empty to pattern deletes matched runes.
		sep("a-c", "a-c", ""): "-",

		// A rune range which overlaps a single rune recorded earlier
		// takes over that rune.
		sep("中", "中一-龥", "XY"):  "Y",
		sep("中一", "中一-龥", "XY"): "YY",

		// A rune which is not matched is kept as is, including a valid
		// U+FFFD rune and invalid bytes. See #65.
		sep("a\uFFFDb", "a", "x"):      "x\uFFFDb",
		sep("\uFFFDa", "a", "x"):       "\uFFFDx",
		sep("a\xffb", "a", "x"):        "x\xffb",
		sep("a\xff\xfe b", "a-b", "X"): "X\xff\xfe X",

		// A rune can be translated to a NUL rune. See #66.
		sep("hello", "h", "\x00"):  "\x00ello",
		sep("hello", "l", "\x00x"): "he\x00\x00o",
	})
}

func TestTranslateReferenceSelectorSemantics(t *testing.T) {
	// These cases follow Ruby String#tr and Perl tr/// character-selector
	// semantics: '-' is a range only between two characters, edge '-' and
	// backslashes are literals, and complemented translation uses the last
	// rune of the replacement selector.
	cases := []struct {
		name, str, from, to, want string
	}{
		{"trailing dash after range", "abc", "^a", "x-y-", "a--"},
		{"trailing dash after literals", "abc", "^a", "xy-", "a--"},
		{"trailing dash after range in selector", "abc", "^a", "a-c-", "a--"},
		{"trailing escaped dash", "abc", "^a", `x-y\-`, "a--"},
		{"trailing backslash", "abc", "^a", `x-y\`, `a\\`},
		{"dash-only replacement", "abc", "^a", "---", "a--"},
		{"single dash replacement", "abc", "^a", "-", "a--"},
		{"caret in replacement is literal", "abc", "^a", "^", "a^^"},
		{"leading dash in replacement", "abc", "^a", "-x", "axx"},
		{"range endpoint is last replacement", "abc", "^a", "x-yz", "azz"},
		{"longer replacement uses last rune", "abc", "^a", "xyz", "azz"},
		{"empty replacement deletes complement", "abc", "^a", "", "a"},
		{"short normal replacement", "abc", "abc", "x", "xxx"},
		{"longer normal replacement ignores extra", "abc", "a", "xyz", "xbc"},
		{"normal trailing dash", "abc", "abc", "x-y-", "xy-"},
		{"normal dash-only replacement", "abc", "abc", "---", "---"},
		{"same endpoint replacement range then rune", "ab", "ab", "x-xy", "xy"},
		{"same endpoint replacement range then range", "abcd", "a-d", "x-xm-o", "xmno"},
		{"rune then same endpoint replacement range", "abcd", "a-d", "wx-xy", "wxyy"},
		{"same endpoint replacement ranges in a row", "abc", "a-c", "x-xy-yz-z", "xyz"},
		{"same endpoint replacement range of wide runes", "abc", "abc", "α-αβ", "αββ"},
		{"last same endpoint replacement range repeats", "abc", "a-c", "wx-x", "wxx"},
		{"leading dash selector", "a-b", "-", "x", "axb"},
		{"trailing dash selector", "a-b", "a-", "x", "xxb"},
		{"escaped leading caret", "a^", `\^`, "x", "ax"},
		{"intentional extension: lone caret is full set", "abc", "^", "x", "xxx"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Translate(c.str, c.from, c.to); got != c.want {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.str, c.from, c.to, got, c.want)
			}
		})
	}
}

func TestTranslateIntentionalExtensions(t *testing.T) {
	// These behaviors are deliberately kept for xstrings compatibility even
	// though some reference implementations differ.
	cases := []struct {
		name, str, from, to, want string
	}{
		{"descending range", "hello", "z-a", "a-z", "svool"},
		{"lone caret matches every rune", "abc", "^", "x", "xxx"},
		{"same endpoint range maps one rune", "abc", "a-a", "x", "xbc"},
		{"dash-only selector targets dash", "a-b", "---", "x", "axb"},
		{"dash-only replacement maps dashes", "abc", "abc", "---", "---"},
		{"complement empty replacement deletes", "abc", "^a", "", "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Translate(c.str, c.from, c.to); got != c.want {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.str, c.from, c.to, got, c.want)
			}
		})
	}
}

func TestTranslateReplacementCharacterPatterns(t *testing.T) {
	cases := []struct {
		name, str, from, to, want string
	}{
		{"from start", "\uFFFDa", "\uFFFDa", "xy", "xy"},
		{"from middle", "a\uFFFDb", "a\uFFFDb", "xyz", "xyz"},
		{"from end", "a\uFFFD", "a\uFFFD", "xy", "xy"},
		{"to start", "ab", "ab", "\uFFFDx", "\uFFFDx"},
		{"to middle", "abc", "abc", "x\uFFFDy", "x\uFFFDy"},
		{"to end", "ab", "ab", "x\uFFFD", "x\uFFFD"},
		{"repeated last rune", "abc", "abc", "x\uFFFD", "x\uFFFD\uFFFD"},
		{"from ascending range", "\uFFFC\uFFFD", "\uFFFC-\uFFFD", "a-b", "ab"},
		{"from descending range", "\uFFFD\uFFFC", "\uFFFD-\uFFFC", "a-b", "ab"},
		{"to ascending range", "ab", "ab", "\uFFFC-\uFFFD", "\uFFFC\uFFFD"},
		{"to descending range", "ab", "ab", "\uFFFD-\uFFFC", "\uFFFD\uFFFC"},
		{"escaped literal", "\uFFFDa", "\\\uFFFDa", "xy", "xy"},
		{"reverted pattern", "\uFFFDab", "^\uFFFDa", "x", "\uFFFDax"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Translate(c.str, c.from, c.to); got != c.want {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.str, c.from, c.to, got, c.want)
			}
		})
	}
}

func TestTranslatorLiteralDashAndBackslashPatterns(t *testing.T) {
	// A leading/trailing dash or backslash is a literal character, matching
	// Ruby String#tr and Perl tr/// character-selector semantics.
	cases := []struct {
		name, pattern, str, want, complemented string
		toRune                                 rune
	}{
		{"dash", "-", "a-b", "axb", "x-x", '-'},
		{"dashes", "---", "a-b", "axb", "x-x", '-'},
		{"backslash", `\\`, "a-b", "a-b", "xxx", '\\'},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Translate(c.str, c.pattern, "x"); got != c.want {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.str, c.pattern, "x", got, c.want)
			}
			if got := Translate("\uFFFDab", c.pattern, "x"); got != "\uFFFDab" {
				t.Errorf("Translate with from %q = %q, want %q", c.pattern, got, "\uFFFDab")
			}
			if got := Translate(c.str, "^"+c.pattern, "x"); got != c.complemented {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.str, "^"+c.pattern, "x", got, c.complemented)
			}
			tr := NewTranslator("ab", c.pattern)
			if got, matched := tr.TranslateRune('a'); !matched || got != c.toRune {
				t.Errorf("TranslateRune with to %q = (%U, %v), want (%U, true)", c.pattern, got, matched, c.toRune)
			}
		})
	}
}

func TestDeleteCountReplacementCharacterPatterns(t *testing.T) {
	str := "\uFFFDa\uFFFDb"
	for _, pattern := range []string{"\uFFFDa", "a\uFFFD"} {
		if got := Delete(str, pattern); got != "b" {
			t.Errorf("Delete(%q, %q) = %q, want %q", str, pattern, got, "b")
		}
		if got := Count(str, pattern); got != 3 {
			t.Errorf("Count(%q, %q) = %d, want 3", str, pattern, got)
		}
		tr := NewTranslator(pattern, "")
		if got, matched := tr.TranslateRune(utf8.RuneError); !matched || got != utf8.RuneError {
			t.Errorf("TranslateRune for deletion with from %q = (%U, %v)", pattern, got, matched)
		}
	}
}

func TestTranslateCountDeleteConsistency(t *testing.T) {
	// Count reports how many runes match the pattern and Delete removes
	// exactly those runes, so Delete must not drop anything else. This used
	// to fail for U+FFFD and for invalid bytes. See #65.
	inputs := []string{"a\uFFFDb", "a\xffb", "\uFFFD\uFFFD", "hello 世界", "中\uFFFDb", ""}
	patterns := []string{"a-z", "a", "^a-z", "中", "\uFFFD", "^"}

	for _, str := range inputs {
		for _, pattern := range patterns {
			got := Len(Delete(str, pattern)) + Count(str, pattern)

			if want := Len(str); got != want {
				t.Fatalf("Len(Delete(%q, %q)) + Count(%q, %q) = %d, want %d",
					str, pattern, str, pattern, got, want)
			}
		}
	}
}

func TestDelete(t *testing.T) {
	runner := func(str string) string {
		input := strings.Split(str, separator)
		return Delete(input[0], input[1])
	}

	runTestCases(t, runner, _M{
		sep("hello", "aeiou"): "hll",
		sep("hello", "a-k"):   "llo",
		sep("hello", "^a-k"):  "he",

		sep("中文字符测试", "文中谁敢试？"): "字符测",

		// An empty pattern deletes nothing.
		sep("hello", ""): "hello",
		sep("", "a"):     "",

		// Intentional xstrings extension: a lone "^" deletes every rune.
		sep("abc", "^"): "",

		sep("a\x00b", "\x00"):    "ab",
		sep("abc\uFFFD", "a-c-"): "\uFFFD",

		// Nothing matches, the input is returned untouched.
		sep("a\uFFFDb", "z"): "a\uFFFDb",
	})
}

func TestCount(t *testing.T) {
	runner := func(str string) string {
		input := strings.Split(str, separator)
		return fmt.Sprint(Count(input[0], input[1]))
	}

	runTestCases(t, runner, _M{
		sep("hello", "aeiou"): "2",
		sep("hello", "a-k"):   "2",
		sep("hello", "^a-k"):  "3",

		sep("中文字符测试", "文中谁敢试？"): "3",

		// An empty string or pattern counts zero runes.
		sep("hello", ""): "0",
		sep("", "a"):     "0",

		sep("hello", "l"):        "2",
		sep("hello", "^e-l"):     "1",
		sep("abc", "^"):          "3",
		sep("abcdef", "a-cx-z"):  "3",
		sep("abc\uFFFD", "a-c-"): "3",
	})
}

func TestSqueeze(t *testing.T) {
	runner := func(str string) string {
		input := strings.Split(str, separator)
		return Squeeze(input[0], input[1])
	}

	runTestCases(t, runner, _M{
		sep("hello", ""):             "helo",
		sep("hello     world", ""):   "helo world",
		sep("hello     world", " "):  "hello world",
		sep("hello     world", "  "): "hello world",
		sep("hello", "a-k"):          "hello",
		sep("hello", "^a-k"):         "helo",
		sep("hello", "^a-l"):         "hello",
		sep("foooo baaaaar", "a"):    "foooo bar",

		sep("打打打打个劫！！", ""):  "打个劫！",
		sep("打打打打个劫！！", "打"): "打个劫！！",

		sep("", ""):          "",
		sep("a", ""):         "a",
		sep("aa", ""):        "a",
		sep("aaa", "b"):      "aaa",
		sep("aaabbb", "a-b"): "ab",
		sep("中中中", "中"):      "中",

		// "-" is a pattern character, escape it to match a literal dash.
		sep("a-b--c", `\-`): "a-b-c",

		// Preserve bytes outside the runes being squeezed.
		sep("aa\xffb", "a"):     "a\xffb",
		sep("aa\xffb", "z"):     "aa\xffb",
		sep("aa\xffb", ""):      "a\xffb",
		sep("aa\xff\xfeb", "a"): "a\xff\xfeb",
		sep("\xffaab", "a"):     "\xffab",
		sep("aa中中\xff", "中"):    "aa中\xff",

		// Distinct invalid byte sequences are not repeated runes, even
		// though they all decode to utf8.RuneError.
		sep("\xff\xfe", ""):         "\xff\xfe",
		sep("aa\xff\xfe", ""):       "a\xff\xfe",
		sep("\xff\uFFFD", ""):       "\xff\uFFFD",
		sep("\xff\uFFFD", "\uFFFD"): "\xff\uFFFD",
		sep("\xff\xff", ""):         "\xff",
		sep("\xff\xff", "\uFFFD"):   "\xff",
		sep("\xff\xff", "a"):        "\xff\xff",
	})
}

func TestTranslatorHasPattern(t *testing.T) {
	cases := []struct {
		from string
		to   string
		want bool
	}{
		{"", "", false},
		{"", "x", false},
		{"a", "", true},
		{"a", "b", true},
		{"^", "", true},
		{"^a", "b", true},
	}

	for _, c := range cases {
		if got := NewTranslator(c.from, c.to).HasPattern(); got != c.want {
			t.Fatalf("NewTranslator(%q, %q).HasPattern() = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestTranslatorTranslateRune(t *testing.T) {
	cases := []struct {
		from, to string
		r        rune
		result   rune
		matched  bool
	}{
		// A regular 1:1 mapping.
		{"a-c", "x-z", 'a', 'x', true},
		{"a-c", "x-z", 'b', 'y', true},
		{"a-c", "x-z", 'c', 'z', true},
		{"a-c", "x-z", 'd', 'd', false},
		{"a-c", "x-z", '中', '中', false},

		// A reverted pattern matches every rune but the listed ones.
		{"^a-c", "z", 'a', 'a', false},
		{"^a-c", "z", 'd', 'z', true},
		// Intentional xstrings extension: a lone "^" matches every rune.
		{"^", "z", 0, 'z', true},
		{"^", "z", '\U0010ffff', 'z', true},
		{"^", "z", utf8.RuneError, 'z', true},

		// In "delete" mode (empty to pattern) matched runes are mapped to
		// utf8.RuneError, which is then dropped by Translate.
		{"ab", "", 'a', utf8.RuneError, true},
		{"ab", "", 'x', 'x', false},

		// A mapping whose target rune is U+0000 is a regular mapping. See #66.
		{"h", "\x00", 'h', 0, true},
		{"h", "\x00", 'x', 'x', false},

		// Without any pattern every rune is returned as is.
		{"", "", 'a', 'a', false},
	}

	for _, c := range cases {
		tr := NewTranslator(c.from, c.to)
		result, matched := tr.TranslateRune(c.r)

		if result != c.result || matched != c.matched {
			t.Fatalf("NewTranslator(%q, %q).TranslateRune(%q) = (%q, %v), want (%q, %v)",
				c.from, c.to, c.r, result, matched, c.result, c.matched)
		}
	}
}

func TestTranslatorTranslateRuneInvalidInputs(t *testing.T) {
	cases := []struct {
		name, from, to string
	}{
		{"ASCII literal", "a", "x"},
		{"ASCII deletion", "a", ""},
		{"mixed literals", "中a", "xy"},
		{"complement", "^a", "x"},
		{"complement deletion", "^a", ""},
		{"standalone complement", "^", "x"},
		{"standalone complement deletion", "^", ""},
		{"range only", "a-c", "x"},
		{"Unicode only", "中", "x"},
		{"empty pattern", "", "x"},
	}

	for _, c := range cases {
		for _, r := range []rune{-1, -2, -1 << 31, 0xd800, 0xdfff, 0x110000, 1<<31 - 1} {
			t.Run(fmt.Sprintf("%s/%d", c.name, r), func(t *testing.T) {
				defer func() {
					if failure := recover(); failure != nil {
						t.Errorf("TranslateRune(%d) panicked: %v", r, failure)
					}
				}()

				tr := NewTranslator(c.from, c.to)
				if c.from == "^a" && tr.quickDict == nil {
					t.Fatal("expected ASCII complement to use quickDict")
				}
				if c.from == "^" && tr.quickDict != nil {
					t.Fatal("expected standalone complement to have no quickDict")
				}

				result, matched, deleted := tr.translateRune(r)
				if result != r || matched || deleted {
					t.Errorf("translateRune(%d) = (%d, %v, %v), want (%d, false, false)",
						r, result, matched, deleted, r)
				}

				result, matched = tr.TranslateRune(r)
				if result != r || matched {
					t.Errorf("NewTranslator(%q, %q).TranslateRune(%d) = (%d, %v), want (%d, %v)",
						c.from, c.to, r, result, matched, r, false)
				}
			})
		}
	}
}

func TestTranslatorReuse(t *testing.T) {
	tr := NewTranslator("aeiou", "12345")

	runTestCases(t, tr.Translate, _M{
		"hello": "h2ll4",
		"world": "w4rld",
		"":      "",
		"aeiou": "12345",
		"xyz":   "xyz",
	})
}

func TestTranslatePatternParserBoundaries(t *testing.T) {
	// Public API cases that exercise the parser edges: trailing backslashes,
	// escaped range endpoints, and dash-only patterns.
	cases := []struct {
		name, str, from, to, want string
	}{
		{"trailing backslash after literal", "abc", `a\`, "x", "xbc"},
		{"trailing backslash maps both runes", `a\b`, `a\`, "x", "xxb"},
		{"escaped dash as range endpoint", "a-b", `a-\-`, "x", "xxb"},
		{"escaped leading dash", "a-b", `-\-`, "x", "axb"},
		{"escaped dash after literal", `a-b`, `a\-`, "x", `xxb`},
		{"range with trailing literals", "abcd", "a-bcd", "x", "xxxx"},
		{"two ranges", "abcdef", "a-bd-e", "x", "xxcxxf"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Translate(c.str, c.from, c.to); got != c.want {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.str, c.from, c.to, got, c.want)
			}
		})
	}
}

func TestNextRuneRange(t *testing.T) {
	cases := []struct {
		name       string
		str        string
		last       rune
		remaining  string
		start, end rune
		step       rune
	}{
		{"empty", "", noRune, "", utf8.RuneError, noRune, 0},
		{"empty with pending rune", "", 'a', "", 'a', noRune, 0},
		{"single rune", "a", noRune, "", 'a', noRune, 0},
		{"two runes", "ab", noRune, "", 'a', 'b', 0},
		{"two runes with remainder", "abc", noRune, "c", 'a', 'b', 0},
		{"leading dash", "-a", noRune, "", '-', 'a', 0},
		{"trailing dash", "-", noRune, "", '-', noRune, 0},
		{"trailing dash with pending rune", "-", 'a', "", 'a', '-', 0},
		{"ascending range", "a-c", noRune, "", 'a', 'c', 1},
		{"ascending range with remainder", "a-cx", noRune, "x", 'a', 'c', 1},
		{"descending range", "c-a", noRune, "", 'c', 'a', -1},
		{"range with pending rune", "-x", 'a', "", 'a', 'x', 1},
		{"same endpoint range", "a-a", noRune, "", 'a', noRune, 0},
		{"escaped literal", `\a`, noRune, "", 'a', noRune, 0},
		{"escaped dash", `\-`, noRune, "", '-', noRune, 0},
		{"escaped dash after literal", `a\-`, noRune, "", 'a', '-', 0},
		{"escaped range endpoint", `a-\-`, noRune, "", 'a', '-', -1},
		{"trailing backslash", `\`, noRune, "", '\\', noRune, 0},
		{"trailing backslash with pending rune", `a\`, noRune, "", 'a', '\\', 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			remaining, start, end, step := nextRuneRange(c.str, c.last)
			if remaining != c.remaining || start != c.start || end != c.end || step != c.step {
				t.Errorf("nextRuneRange(%q, %d) = (%q, %U, %U, %d), want (%q, %U, %U, %d)",
					c.str, c.last, remaining, start, end, step, c.remaining, c.start, c.end, c.step)
			}
		})
	}
}

func TestNextLiteralRune(t *testing.T) {
	cases := []struct {
		name  string
		str   string
		want  rune
		nextI int
	}{
		{"empty", "", utf8.RuneError, 0},
		{"escaped rune", `\b`, 'b', 2},
		{"ordinary rune", "ab", 'a', 1},
		{"trailing backslash", `\`, '\\', 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, nextI := nextLiteralRune(c.str)
			if got != c.want || nextI != c.nextI {
				t.Errorf("nextLiteralRune(%q) = (%U, %d), want (%U, %d)",
					c.str, got, nextI, c.want, c.nextI)
			}
		})
	}
}

func TestTranslatorOverlappingRanges(t *testing.T) {
	cases := []struct {
		name string
		str  string
		from string
		to   string
		want string
	}{
		{"later range overrides earlier range", "amnopz", "a-zm-p", "A-Z1-4", "A1234Z"},
		{"later single rune overrides earlier range", "almz", "a-zm", "A-Z1", "AL1Z"},
		{"later range overrides earlier single rune", "almz", "ma-z", "1A-Z", "ALMZ"},
		{"descending to range", "abc", "a-c", "z-x", "zyx"},
		{"adjacent ranges with continuous mapping", "abcdef", "a-cd-f", "A-CD-F", "ABCDEF"},
		// Nested ranges whose later ranges end first, plus an earlier
		// range that starts after the others.
		{"nested ranges ending in reverse order", "abcdefghijklmnopqrstuvwxyz", "f-zb-yc-xd-we-v", "A-UA-XA-VA-TA-R", "aAAAABCDEFGHIJKLMNOPQRTVXU"},
		{"reverted ranges", "abcxyz", "^a-c", "*", "abc***"},
		{"deletion ranges", "abcxyz", "a-c", "", "xyz"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Translate(c.str, c.from, c.to); got != c.want {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.str, c.from, c.to, got, c.want)
			}
		})
	}
}

func manyRangePatterns(n int) (from, to string) {
	var fromBuilder, toBuilder strings.Builder

	for i := 0; i < n; i++ {
		lo := rune(0x10000 + i*4)
		hi := lo + 1
		fromBuilder.WriteRune(lo)
		fromBuilder.WriteByte('-')
		fromBuilder.WriteRune(hi)
		toBuilder.WriteRune(lo + 0x4000)
		toBuilder.WriteByte('-')
		toBuilder.WriteRune(hi + 0x4000)
	}

	return fromBuilder.String(), toBuilder.String()
}

func TestTranslatorManyRanges(t *testing.T) {
	const n = 4096
	from, to := manyRangePatterns(n)
	tr := NewTranslator(from, to)

	first := rune(0x10000)
	middle := rune(0x10000 + (n/2)*4)
	last := rune(0x10000 + (n-1)*4 + 1)
	miss := first + 2
	input := string([]rune{first, middle, last, miss, 'a'})
	want := string([]rune{first + 0x4000, middle + 0x4000, last + 0x4000, miss, 'a'})

	if got := tr.Translate(input); got != want {
		t.Errorf("Translate(%q) = %q, want %q", input, got, want)
	}
}

func BenchmarkTranslatorManyRanges(b *testing.B) {
	from, to := manyRangePatterns(20000)
	tr := NewTranslator(from, to)

	// Runes that miss every range used to scan all ranges for each rune.
	input := strings.Repeat(string(rune(0x10002)), 20000)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := tr.Translate(input); got != input {
			b.Fatalf("Translate(%q) = %q, want unchanged input", input, got)
		}
	}
}
