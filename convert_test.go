// Copyright 2015 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"sort"
	"strings"
	"testing"
)

func TestToSnakeCaseAndToKebabCase(t *testing.T) {
	cases := _M{
		"HTTPServer":         "http_server",
		"_camelCase":         "_camel_case",
		"NoHTTPS":            "no_https",
		"Wi_thF":             "wi_th_f",
		"_AnotherTES_TCaseP": "_another_tes_t_case_p",
		"ALL":                "all",
		"_HELLO_WORLD_":      "_hello_world_",
		"HELLO_WORLD":        "hello_world",
		"HELLO____WORLD":     "hello____world",
		"TW":                 "tw",
		"_C":                 "_c",
		"http2xx":            "http_2xx",
		"HTTP2XX":            "http2_xx",
		"HTTP20xOK":          "http_20x_ok",
		"HTTP20xStatus":      "http_20x_status",
		"HTTP-20xStatus":     "http_20x_status",
		"a":                  "a",
		"Duration2m3s":       "duration_2m3s",
		"Bld4Floor3rd":       "bld4_floor_3rd",
		" _-_ ":              "_____",
		"a1b2c3d":            "a_1b2c3d",
		"A//B%%2c":           "a//b%%2c",

		"HTTP状态码404/502Error": "http_状态码404/502_error",
		"中文(字符)":              "中文(字符)",
		"混合ABCWords与123数字456": "混合_abc_words_与123_数字456",

		"  sentence case  ": "__sentence_case__",
		" Mixed-hyphen case _and SENTENCE_case and UPPER-case": "_mixed_hyphen_case__and_sentence_case_and_upper_case",
		"FROM CamelCase to snake/kebab-case":                   "from_camel_case_to_snake/kebab_case",

		"": "",
		"Abc\uFFFDE\uFFFDf\uFFFDd\uFFFD2\uFFFD00z\uFFFDZZ\uFFFDZZ": "abc_\uFFFDe\uFFFDf\uFFFDd_\uFFFD2\uFFFD00z_\uFFFDzz\uFFFDzz",
		"\uFFFD\uFFFD\uFFFD\uFFFD\uFFFD":                           "\uFFFD\uFFFD\uFFFD\uFFFD\uFFFD",

		"abc_123_def": "abc_123_def",

		// Keep unchanged bytes distinct from a literal replacement rune.
		"HTTP\xffStatus":   "http_\xffstatus",
		"HTTP\xfeStatus":   "http_\xfestatus",
		"HTTP\uFFFDStatus": "http_\uFFFDstatus",
		"file\xff_name":    "file\xff_name",
		"Name\xff":         "name\xff",

		// Samples from the package document.
		"FirstName": "first_name",
		"GO_PATH":   "go_path",
		"GO PATH":   "go_path",
		"GO-PATH":   "go_path",

		// Keep combining marks with their base letter, including when
		// the last capital starts a new word after an acronym.
		"Cafe\u0301Name":     "cafe\u0301_name",
		"re\u0301sume\u0301": "re\u0301sume\u0301",
		"HTTPE\u0301tat":     "http_e\u0301tat",
		"a\u0302\u0301B":     "a\u0302\u0301_b",

		// Titlecase letters start words just like their uppercase forms.
		"ǅuro":       "ǆuro",
		"myǅuro":     "my_ǆuro",
		"Firstǈubav": "first_ǉubav",
		"HTTPǅuro":   "http_ǆuro",
		"myǆuro":     "myǆuro",
		"ᾈuro":       "ᾀuro",
		"myᾈuro":     "my_ᾀuro",
		"Ǆuro":       "ǆuro",

		// Already separated words are kept.
		"HTTP_20x_OK": "http_20x_ok",
		"1_2":         "1_2",

		"aB":   "a_b",
		"AB":   "ab",
		"Ab":   "ab",
		"A1":   "a1",
		"AB12": "ab12",

		// A digit in front of a word is kept in the same word, a digit
		// before an upper case rune gets its own connector.
		"12AB": "12_ab",
		"1A":   "1_a",

		// A connector ('_', '-' or space) that directly follows another
		// punctuation rune is still a connector and must be converted, not
		// kept verbatim. ('_' and '-' are themselves Unicode punctuation.)
		"a._b":      "a._b",
		"a.-b":      "a._b",
		"foo.__bar": "foo.__bar",
		"x!_y":      "x!_y",
		"1,-2":      "1,_2",

		// Punctuation and non-alphabet runes are kept as is.
		"a.b":  "a.b",
		"a'b":  "a'b",
		"a😀b":  "a_😀_b",
		"😀ABC": "😀_abc",

		// CJK runes are not alphabetic, so they act like other runes.
		"中ABC": "中_abc",
		"ABC中": "abc_中",
	}

	runTestCases(t, ToSnakeCase, cases)

	for k, v := range cases {
		cases[k] = strings.Replace(v, "_", "-", -1)
	}

	runTestCases(t, ToKebabCase, cases)
}

func TestToCamelCase(t *testing.T) {
	runTestCases(t, ToCamelCase, _M{
		"option_A":        "optionA",
		"option-A":        "optionA",
		"option A":        "optionA",
		"HTTP_X":          "httpX",
		"é_Ö":             "éÖ",
		"a__B":            "a_B",
		"http_server":     "httpServer",
		"_camel_case":     "_camelCase",
		"no_https":        "noHttps",
		"_complex__case_": "_complex_Case_",
		" complex -case ": " complex Case ",
		"all":             "all",
		"GOLANG_IS_GREAT": "golangIsGreat",
		"GOLANG":          "golang",
		"a":               "a",
		"好":               "好",

		"FROM CamelCase to snake/kebab-case": "fromCamelCaseToSnake/kebabCase",

		"": "",

		// Samples from the package document.
		"some words":   "someWords",
		"hello-world":  "helloWorld",
		"hello world":  "helloWorld",
		"HELLO":        "hello",
		"helloWORLD":   "helloWORLD",
		"some_1_thing": "some1Thing",
		"1_abc":        "1Abc",
		"abc_1":        "abc1",
		"v1_2v":        "v12v",
		"a__b":         "a_B",
		"a  b":         "a B",
		"1_2":          "12",
		"_a_B_":        "_aB_",
		"中文_测试":        "中文测试",

		// Titlecase runes are capitalized word starts. Use ToTitle, not
		// ToUpper, so the titlecase form is preserved when capitalizing.
		"ǅuro":     "ǆuro",
		"ǆuro":     "ǆuro",
		"Ǆuro":     "ǆuro",
		"my-ǅuro":  "myǅuro",
		"my-ǆuro":  "myǅuro",
		"HTTPǅuro": "httpǆuro",
		"ᾈuro":     "ᾀuro",
	})
}

func TestToPascalCase(t *testing.T) {
	runTestCases(t, ToPascalCase, _M{
		"option_A":        "OptionA",
		"option-A":        "OptionA",
		"option A":        "OptionA",
		"HTTP_X":          "HttpX",
		"é_Ö":             "ÉÖ",
		"a__B":            "A_B",
		"http_server":     "HttpServer",
		"_camel_case":     "_CamelCase",
		"no_https":        "NoHttps",
		"_complex__case_": "_Complex_Case_",
		" complex -case ": " Complex Case ",
		"all":             "All",
		"GOLANG_IS_GREAT": "GolangIsGreat",
		"GOLANG":          "Golang",
		"a":               "A",
		"好":               "好",

		"FROM CamelCase to snake/kebab-case": "FromCamelCaseToSnake/kebabCase",

		"": "",

		"some words":   "SomeWords",
		"hello-world":  "HelloWorld",
		"HELLO":        "Hello",
		"helloWORLD":   "HelloWORLD",
		"some_1_thing": "Some1Thing",
		"1_abc":        "1Abc",
		"abc_1":        "Abc1",
		"v1_2v":        "V12v",
		"a__b":         "A_B",
		"a  b":         "A B",
		"1_2":          "12",
		"_a_B_":        "_AB_",
		"中文_测试":        "中文测试",

		// Titlecase runes are capitalized word starts. Use ToTitle, not
		// ToUpper, so the titlecase form is preserved when capitalizing.
		"ǅuro":     "ǅuro",
		"ǆuro":     "ǅuro",
		"Ǆuro":     "ǅuro",
		"my-ǅuro":  "Myǅuro",
		"my-ǆuro":  "Myǅuro",
		"HTTPǅuro": "Httpǆuro",
		"ᾈuro":     "ᾈuro",
	})
}

func BenchmarkSwapCase(b *testing.B) {
	for _, tc := range []struct {
		name, input string
	}{
		{"short", "SwapCase"},
		{"unchanged", strings.Repeat("中文 12345! ", 80)},
		{"mixed", strings.Repeat("Go ǅ 中文 42 ", 80)},
		{"ascii", strings.Repeat("UpperLower", 100)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.input)))
			for i := 0; i < b.N; i++ {
				SwapCase(tc.input)
			}
		})
	}
}

func TestSwapCase(t *testing.T) {
	runTestCases(t, SwapCase, _M{
		"swapCase": "SWAPcASE",
		"Θ~λa云Ξπ":  "θ~ΛA云ξΠ",
		"a":        "A",

		"": "",

		"A":     "a",
		"HELLO": "hello",
		"Hello": "hELLO",
		"1":     "1",
		"中":     "中",
		"ß":     "ß",    // unicode.ToUpper("ß") is "ß" in Go.
		"ǅabc":  "ǆABC", // Titlecase letters swap to lowercase.
		"ǆABC":  "Ǆabc",
		"Ǆabc":  "ǆABC", // Uppercase member of the digraph triple.
		"ᾈ":     "ᾀ",    // Greek titlecase letter swaps to lowercase.
		"ᾀ":     "ᾈ",
		"ა":     "Ა", // Georgian guard: lowercase uses ToUpper, not ToTitle (identity).
		"İ":     "i",

		// Bytes outside cased runes are preserved, including invalid UTF-8.
		"\xff":          "\xff",
		"\xffAb":        "\xffaB",
		"A\xffb":        "a\xffB",
		"Ab\xff":        "aB\xff",
		"A\xff\xfeb":    "a\xff\xfeB",
		"A\xe2\x82":     "a\xe2\x82",
		"İ\xffλ\uFFFD中": "i\xffΛ\uFFFD中",
		"中ß\xffİ--ǆ☃":   "中ß\xffi--Ǆ☃",
		"123中ß\xfe":     "123中ß\xfe",
	})
}

func TestFirstRuneToUpper(t *testing.T) {
	runTestCases(t, FirstRuneToUpper, _M{
		"ǅuro":          "Ǆuro",
		"ǈubav":         "Ǉubav",
		"ⅳ chapter":     "Ⅳ chapter",
		"ⓐ label":       "Ⓐ label",
		"hello, world!": "Hello, world!",
		"Hello, world!": "Hello, world!",
		"你好，世界！":        "你好，世界！",
		"a":             "A",

		"": "",

		// A first rune without an uppercase mapping is kept as is.
		"1abc":    "1abc",
		"中abc":    "中abc",
		"ßabc":    "ßabc",
		"\xffabc": "\xffabc",
	})
}

func TestFirstRuneToLower(t *testing.T) {
	runTestCases(t, FirstRuneToLower, _M{
		"ǅuro":          "ǆuro",
		"ǈubav":         "ǉubav",
		"Ⅳ chapter":     "ⅳ chapter",
		"Ⓐ label":       "ⓐ label",
		"hello, world!": "hello, world!",
		"Hello, world!": "hello, world!",
		"你好，世界！":        "你好，世界！",
		"a":             "a",
		"A":             "a",

		"": "",

		"1abc": "1abc",
		"İabc": "iabc",
	})
}

func TestShuffle(t *testing.T) {
	// It seems there is no reliable way to test shuffled string.
	// Runner just make sure shuffled string has the same runes as origin string.
	runner := func(str string) string {
		s := Shuffle(str)
		slice := sort.StringSlice(strings.Split(s, ""))
		slice.Sort()
		return strings.Join(slice, "")
	}

	runTestCases(t, runner, _M{
		"":            "",
		"facgbheidjk": "abcdefghijk",
		"尝试中文":        "中尝文试",
		"zh英文hun排":    "hhnuz排文英",

		"a": "a",
		"中": "中",
	})
}

type testShuffleSource int

// A generated random number sequance just for testing.
var testShuffleTable = []int64{
	1874068156324778273,
	3328451335138149956,
	5263531936693774911,
	7955079406183515637,
	2703501726821866378,
	2740103009342231109,
	6941261091797652072,
	1905388747193831650,
	7981306761429961588,
	6426100070888298971,
	4831389563158288344,
	261049867304784443,
	1460320609597786623,
	5600924393587988459,
	8995016276575641803,
	732830328053361739,
	5486140987150761883,
	545291762129038907,
	6382800227808658932,
	2781055864473387780,
	1598098976185383115,
	4990765271833742716,
	5018949295715050020,
	2568779411109623071,
	3902890183311134652,
	4893789450120281907,
	2338498362660772719,
	2601737961087659062,
	7273596521315663110,
	3337066551442961397,
	8121576815539813105,
	2740376916591569721,
	8249030965139585917,
	898860202204764712,
	9010467728050264449,
	685213522303989579,
	2050257992909156333,
	6281838661429879825,
	2227583514184312746,
	2873287401706343734,
}

func (src *testShuffleSource) Int63() int64 {
	n := testShuffleTable[int(*src)%len(testShuffleTable)]
	(*src)++
	return n
}

func (*testShuffleSource) Seed(int64) {}

func TestShuffleSource(t *testing.T) {
	runner := func(str string) string {
		var src testShuffleSource
		return ShuffleSource(str, &src)
	}

	runTestCases(t, runner, _M{
		"":            "",
		"facgbheidjk": "bkgfijached",
		"尝试中文怎么样":     "怎试么中样尝文",
		"zh英文hun排":    "zuhh文n英排",

		// The test source swaps the first two of these three units.
		"\x80\xc3!": "À!",

		"a": "a",
		"中": "中",
	})
}

func TestSuccessor(t *testing.T) {
	runTestCases(t, Successor, _M{
		"":          "",
		"abcd":      "abce",
		"THX1138":   "THX1139",
		"<<koala>>": "<<koalb>>",
		"1999zzz":   "2000aaa",
		"ZZZ9999":   "AAAA0000",
		"***":       "**+",

		"来点中文试试": "来点中文试诖",

		// A carry stops in front of the rune which generated it when it is
		// about to cross a rune of another kind (letter vs. number).
		"中cZ英ZZ文zZ混9zZ9杂99进z位": "中cZ英ZZ文zZ混9zZ9杂99进aa位",
		"8a_9":                 "8a_10",
		"1*z":                  "1*aa",
		"1 Z":                  "1 AA",
		"0.Z":                  "0.AA",

		// Carries which are absorbed by an alphanumeric rune on the left.
		"z":  "aa",
		"zz": "aaa",
		"Z":  "AA",
		"y9": "z0",
		"a9": "b0",
		"Z9": "AA0",
		"z9": "aa0",
		"8":  "9",

		// A non-ASCII rune is incremented in place.
		"中":   "丮",
		"中中":  "中丮",
		"a中":  "b中",
		"a中z": "b中a",

		// A gap can include arbitrary bytes. Letters of either case
		// can carry across it, but a digit and a letter cannot.
		"y中\xffZ!": "z中\xffA!",
		"8中\xffZ!": "8中\xffAA!",
		"8\xff9z":  "9\xff0a",

		// With no alphanumeric byte, increment the last complete rune
		// only if it reaches the end of the string.
		"\xff\uFFFD": "\xff\uFFFE",
		"中\xe2\x82":  "中\xe2\x82",
		"\u007f":     "\u0080",
		"\uD7FF":     "\uFFFD",

		// Incrementing the largest rune wraps over and yields the
		// replacement rune, as documented.
		"\U0010FFFF": "\uFFFD",

		// A carry rune is inserted in front of the leftmost alphanumeric
		// rune, even when it is not the first rune of the string.
		"-zz": "-aaa",
		"-ZZ": "-AAA",
	})
}

func BenchmarkSuccessor(b *testing.B) {
	for _, tc := range []struct {
		name, input string
	}{
		{"short", "item-099"},
		{"prefix", strings.Repeat("customer_", 1024) + "0099"},
		{"carry", strings.Repeat("Z9", 4096)},
		{"suffix", "z" + strings.Repeat("中文", 1024)},
		{"unicode", strings.Repeat("中文", 1024)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.input)))
			for i := 0; i < b.N; i++ {
				Successor(tc.input)
			}
		})
	}
}
