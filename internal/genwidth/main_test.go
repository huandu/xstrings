// Copyright 2026 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"errors"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read error") }
func (errReader) Close() error             { return nil }

func assertPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestCodepointSet(t *testing.T) {
	s := newSet()
	s.add(-1)
	s.add(maxCodePoint)
	s.add(0x41)
	if !s.bits[0x41] {
		t.Fatal("add(0x41) failed")
	}

	s.remove(-1)
	s.remove(maxCodePoint)
	s.remove(0x41)
	if s.bits[0x41] {
		t.Fatal("remove(0x41) failed")
	}

	if got := s.ranges(); len(got) != 0 {
		t.Fatalf("empty set ranges = %v", got)
	}

	s.addRange(-5, 2)
	s.addRange(0x10, 0x11)
	s.addRange(maxCodePoint-1, maxCodePoint+10)
	want := []widthRange{{0, 2}, {0x10, 0x11}, {maxCodePoint - 1, maxCodePoint - 1}}
	if got := s.ranges(); !equalRanges(got, want) {
		t.Fatalf("ranges = %v, want %v", got, want)
	}

	s.removeRange(-5, 1)
	s.removeRange(maxCodePoint-1, maxCodePoint+10)
	want = []widthRange{{2, 2}, {0x10, 0x11}}
	if got := s.ranges(); !equalRanges(got, want) {
		t.Fatalf("ranges after removeRange = %v, want %v", got, want)
	}

	other := newSet()
	other.addRange(0x10, 0x12)
	other.add(0x20)
	s.union(other)
	want = []widthRange{{2, 2}, {0x10, 0x12}, {0x20, 0x20}}
	if got := s.ranges(); !equalRanges(got, want) {
		t.Fatalf("ranges after union = %v, want %v", got, want)
	}

	s.difference(other)
	want = []widthRange{{2, 2}}
	if got := s.ranges(); !equalRanges(got, want) {
		t.Fatalf("ranges after difference = %v, want %v", got, want)
	}

	s.union(other)
	s.intersect(other)
	want = []widthRange{{0x10, 0x12}, {0x20, 0x20}}
	if got := s.ranges(); !equalRanges(got, want) {
		t.Fatalf("ranges after intersect = %v, want %v", got, want)
	}

	full := newSet()
	full.addRange(0, maxCodePoint)
	want = []widthRange{{0, maxCodePoint - 1}}
	if got := full.ranges(); !equalRanges(got, want) {
		t.Fatalf("full set ranges = %v, want %v", got, want)
	}
}

func equalRanges(a, b []widthRange) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestFetcher(t *testing.T) {
	f := newFetcher()
	if got := ucdFile("EastAsianWidth.txt"); got != unicodeVersion+"/ucd/EastAsianWidth.txt" {
		t.Fatalf("ucdFile = %q", got)
	}

	requests := 0
	f.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       ioutil.NopCloser(strings.NewReader("data:" + r.URL.Path)),
		}, nil
	})

	want := "data:/Public/test.txt"
	if got := f.fetch("test.txt"); got != want {
		t.Fatalf("fetch = %q, want %q", got, want)
	}
	if got := f.fetch("test.txt"); got != want {
		t.Fatalf("cached fetch = %q, want %q", got, want)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}

	bad := newFetcher()
	bad.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})
	assertPanic(t, func() { bad.fetch("test.txt") })

	status := newFetcher()
	status.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Body: ioutil.NopCloser(strings.NewReader(""))}, nil
	})
	assertPanic(t, func() { status.fetch("test.txt") })

	readErr := newFetcher()
	readErr.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: errReader{}}, nil
	})
	assertPanic(t, func() { readErr.fetch("test.txt") })
}

func TestParseHex(t *testing.T) {
	if got := parseHex("00aF"); got != 0xAF {
		t.Fatalf("parseHex = %d, want 175", got)
	}
	assertPanic(t, func() { parseHex("zz") })
}

func TestParseUnicodeTable(t *testing.T) {
	src := "# comment\n\n00A9 ; Extended_Pictographic # COPYRIGHT SIGN\n1F1E6..1F1FF ; Regional_Indicator\n0300 ; Mn ; Extra # combining\n"
	entries := parseUnicodeTable(src)
	want := []tableEntry{
		{0xA9, 0xA9, []string{"Extended_Pictographic"}, " COPYRIGHT SIGN"},
		{0x1F1E6, 0x1F1FF, []string{"Regional_Indicator"}, ""},
		{0x300, 0x300, []string{"Mn", "Extra"}, " combining"},
	}
	if len(entries) != len(want) {
		t.Fatalf("entries = %v, want %v", entries, want)
	}
	for i := range want {
		if entries[i].first != want[i].first || entries[i].last != want[i].last ||
			strings.Join(entries[i].properties, ",") != strings.Join(want[i].properties, ",") ||
			entries[i].comment != want[i].comment {
			t.Fatalf("entry[%d] = %+v, want %+v", i, entries[i], want[i])
		}
	}
}

func TestCategoryWidthSet(t *testing.T) {
	src := strings.Join([]string{
		"0300 ; Mn # combining",
		"20DD ; Me # enclosing",
		"0903 ; Mc # spacing mark",
		"00AD ; Cf # soft hyphen",
		"2028 ; Zl # line separator",
		"2029 ; Zp # paragraph separator",
		"1F3FB ; Sk # EMOJI MODIFIER FITZPATRICK TYPE-1-2",
		"FFE3 ; Sk # FULLWIDTH MACRON",
		"0060 ; Sk # GRAVE ACCENT",
		"4E00 ; Lo # CJK UNIFIED IDEOGRAPH-4E00",
		"3000 ; F # IDEOGRAPHIC SPACE",
		"1100 ; W # HANGUL CHOSEONG KIYEOK",
		"00A1 ; A # INVERTED EXCLAMATION MARK",
		"0041 # LATIN CAPITAL LETTER A without properties",
	}, "\n")

	zero := categoryWidthSet(src, 0)
	for _, cp := range []int{0x300, 0x20DD, 0x903, 0xAD, 0x2028, 0x2029} {
		if !zero.bits[cp] {
			t.Errorf("zero-width set missing U+%04X", cp)
		}
	}
	for _, cp := range []int{0x1F3FB, 0xFFE3, 0x60, 0x4E00, 0x3000, 0x1100, 0xA1} {
		if zero.bits[cp] {
			t.Errorf("zero-width set unexpectedly contains U+%04X", cp)
		}
	}

	wide := categoryWidthSet(src, 2)
	for _, cp := range []int{0x1F3FB, 0xFFE3, 0x3000, 0x1100} {
		if !wide.bits[cp] {
			t.Errorf("wide set missing U+%04X", cp)
		}
	}
	for _, cp := range []int{0x60, 0x4E00, 0xA1, 0x300} {
		if wide.bits[cp] {
			t.Errorf("wide set unexpectedly contains U+%04X", cp)
		}
	}

	narrow := categoryWidthSet(src, 1)
	if !narrow.bits[0x60] || !narrow.bits[0x4E00] || !narrow.bits[0xA1] || narrow.bits[0x1F3FB] {
		t.Fatal("narrow width set mismatch")
	}
}

func TestCategorySetAndPropertySet(t *testing.T) {
	src := "0903 ; Mc # VISARGA\n0300 ; Mn # GRAVE\n"
	mc := categorySet(src, "Mc")
	if !mc.bits[0x903] || mc.bits[0x300] {
		t.Fatal("categorySet mismatch")
	}

	props := "0600..0605 ; Prepended_Concatenation_Mark # ARABIC\n00AD ; Default_Ignorable_Code_Point # SOFT HYPHEN\n0041 ; Other # LATIN A\n"
	prepended := propertySet(props, "Prepended_Concatenation_Mark")
	for cp := 0x600; cp <= 0x605; cp++ {
		if !prepended.bits[cp] {
			t.Fatalf("propertySet missing U+%04X", cp)
		}
	}
	if prepended.bits[0xAD] || prepended.bits[0x41] {
		t.Fatal("propertySet matched unexpected code point")
	}
	if got := propertySet(props, "Default_Ignorable_Code_Point").ranges(); !equalRanges(got, []widthRange{{0xAD, 0xAD}}) {
		t.Fatalf("single code point propertySet = %v", got)
	}
}

func TestVsSet(t *testing.T) {
	src := "0023 FE0E ; text style; # NUMBER SIGN\n231A FE0F ; emoji style; # WATCH\n0023 ; malformed\n1F600 FE0F FE0F ; malformed\n"
	vs15 := vsSet(src, "FE0E")
	if !vs15.bits[0x23] || vs15.bits[0x231A] {
		t.Fatal("vsSet(FE0E) mismatch")
	}
	vs16 := vsSet(src, "FE0F")
	if !vs16.bits[0x231A] || vs16.bits[0x23] || vs16.bits[0x1F600] {
		t.Fatal("vsSet(FE0F) mismatch")
	}
}

func TestHangulJamoZeroWidth(t *testing.T) {
	got := hangulJamoZeroWidth().ranges()
	want := []widthRange{{0x1160, 0x11FF}, {0xD7B0, 0xD7FF}}
	if !equalRanges(got, want) {
		t.Fatalf("hangulJamoZeroWidth = %v, want %v", got, want)
	}
}

func TestWriteTableAndFile(t *testing.T) {
	var buf bytes.Buffer
	writeTable(&buf, "sample", []widthRange{{1, 2}, {0x10FFFF, 0x10FFFF}})
	want := "var sample = []widthRange{\n\t{0x00001, 0x00002},\n\t{0x10FFFF, 0x10FFFF},\n}\n\n"
	if buf.String() != want {
		t.Fatalf("writeTable = %q, want %q", buf.String(), want)
	}

	dir, err := ioutil.TempDir("", "genwidth-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	tables := []struct {
		name   string
		ranges []widthRange
	}{{"sample", []widthRange{{1, 2}}}}
	path := dir + "/out.go"
	writeFile(path, "package xstrings\n\n", tables)
	data, err := ioutil.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "package xstrings\n\nvar sample = []widthRange{\n\t{0x00001, 0x00002},\n}\n" {
		t.Fatalf("writeFile output = %q", string(data))
	}

	assertPanic(t, func() {
		writeFile(dir+"/missing/out.go", "package xstrings\n", nil)
	})
}

// Fixture UCD data small enough to verify the derivation rules without network access.
var testUCDFiles = map[string]string{
	"18.0.0/ucd/extracted/DerivedGeneralCategory.txt": strings.Join([]string{
		"0000 ; Cc # NULL",
		"00AD ; Cf # SOFT HYPHEN",
		"0300..036F ; Mn # COMBINING GRAVE ACCENT..COMBINING LATIN SMALL LETTER X",
		"0903 ; Mc # DEVANAGARI SIGN VISARGA",
		"115F ; Lo # HANGUL CHOSEONG FILLER",
		"2028 ; Zl # LINE SEPARATOR",
		"2029 ; Zp # PARAGRAPH SEPARATOR",
		"20DD ; Me # COMBINING ENCLOSING CIRCLE",
	}, "\n"),
	"18.0.0/ucd/EastAsianWidth.txt": strings.Join([]string{
		"00A1 ; A # INVERTED EXCLAMATION MARK",
		"0300 ; A # COMBINING GRAVE ACCENT",
		"1100..115F ; W # HANGUL CHOSEONG KIYEOK..HANGUL CHOSEONG FILLER",
		"231A..231B ; W # WATCH..HOURGLASS",
		"3000 ; F # IDEOGRAPHIC SPACE",
	}, "\n"),
	"18.0.0/ucd/DerivedCoreProperties.txt": strings.Join([]string{
		"00AD ; Default_Ignorable_Code_Point # SOFT HYPHEN",
		"115F ; Default_Ignorable_Code_Point # HANGUL CHOSEONG FILLER",
		"200B ; Default_Ignorable_Code_Point # ZERO WIDTH SPACE",
		"034F ; Other # COMBINING GRAPHEME JOINER",
	}, "\n"),
	"18.0.0/ucd/PropList.txt": strings.Join([]string{
		"0600..0605 ; Prepended_Concatenation_Mark # ARABIC NUMBER SIGN",
	}, "\n"),
	"18.0.0/ucd/auxiliary/GraphemeBreakProperty.txt": strings.Join([]string{
		"0300 ; Extend # COMBINING GRAVE ACCENT",
		"1F1E6..1F1FF ; Regional_Indicator # REGIONAL INDICATOR SYMBOL",
	}, "\n"),
	"18.0.0/ucd/emoji/emoji-data.txt": strings.Join([]string{
		"00A9 ; Extended_Pictographic # COPYRIGHT SIGN",
		"231A ; Extended_Pictographic # WATCH",
		"1F468 ; Extended_Pictographic # MAN",
	}, "\n"),
	"18.0.0/ucd/emoji/emoji-variation-sequences.txt": strings.Join([]string{
		"0023 FE0E ; text style; # NUMBER SIGN",
		"231A FE0E ; text style; # WATCH",
		"231A FE0F ; emoji style; # WATCH",
		"2640 FE0F ; emoji style; # FEMALE SIGN",
		"2640 FE0E ; text style; # FEMALE SIGN",
	}, "\n"),
	"emoji/12.0/emoji-variation-sequences.txt": strings.Join([]string{
		"0023 FE0F ; emoji style; # NUMBER SIGN",
		"231A FE0E ; text style; # WATCH",
	}, "\n"),
	"18.0.0/ucd/IndicSyllabicCategory.txt": strings.Join([]string{
		"0928 ; Consonant # DEVANAGARI LETTER KA",
		"094D ; Virama # DEVANAGARI SIGN VIRAMA",
		"1039 ; Invisible_Stacker # MYANMAR SIGN VIRAMA",
	}, "\n"),
}

func TestMainGeneration(t *testing.T) {
	origTransport := http.DefaultTransport
	defer func() { http.DefaultTransport = origTransport }()
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, ok := testUCDFiles[strings.TrimPrefix(r.URL.Path, "/Public/")]
		if !ok {
			return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Body: ioutil.NopCloser(strings.NewReader(""))}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: ioutil.NopCloser(strings.NewReader(body))}, nil
	})

	dir, err := ioutil.TempDir("", "genwidth-main-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)

	main()

	widthData, err := ioutil.ReadFile("width_table.go")
	if err != nil {
		t.Fatal(err)
	}
	graphemeData, err := ioutil.ReadFile("width_grapheme_table.go")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(widthData), "var zeroWidthRanges = []widthRange{") ||
		!strings.Contains(string(widthData), "{0x00000, 0x00000},") ||
		!strings.Contains(string(widthData), "{0x00300, 0x0036F},") ||
		!strings.Contains(string(widthData), "{0x01160, 0x011FF},") ||
		!strings.Contains(string(widthData), "{0x0200B, 0x0200B},") ||
		!strings.Contains(string(widthData), "var wideEastAsianRanges = []widthRange{") ||
		!strings.Contains(string(widthData), "{0x01100, 0x0115F},") ||
		!strings.Contains(string(widthData), "{0x0231A, 0x0231B},") ||
		strings.Contains(string(widthData), "{0x000AD,") ||
		strings.Contains(string(widthData), "{0x0600,") {
		t.Fatalf("unexpected width_table.go:\n%s", widthData)
	}

	if !strings.Contains(string(graphemeData), "var extendedPictographicRanges = []widthRange{") ||
		!strings.Contains(string(graphemeData), "{0x000A9, 0x000A9},") ||
		!strings.Contains(string(graphemeData), "var regionalIndicatorRanges = []widthRange{") ||
		!strings.Contains(string(graphemeData), "{0x1F1E6, 0x1F1FF},") ||
		!strings.Contains(string(graphemeData), "var iscViramaRanges = []widthRange{") ||
		!strings.Contains(string(graphemeData), "{0x0094D, 0x0094D},") ||
		!strings.Contains(string(graphemeData), "{0x01039, 0x01039},") ||
		!strings.Contains(string(graphemeData), "var categoryMCRanges = []widthRange{") ||
		!strings.Contains(string(graphemeData), "{0x00903, 0x00903},") ||
		!strings.Contains(string(graphemeData), "var vs16NarrowToWideRanges = []widthRange{") ||
		!strings.Contains(string(graphemeData), "{0x00023, 0x00023},") ||
		!strings.Contains(string(graphemeData), "{0x02640, 0x02640},") ||
		!strings.Contains(string(graphemeData), "var vs15WideToNarrowRanges = []widthRange{") ||
		!strings.Contains(string(graphemeData), "{0x0231A, 0x0231A},") {
		t.Fatalf("unexpected width_grapheme_table.go:\n%s", graphemeData)
	}

	vs15Section := string(graphemeData)[strings.Index(string(graphemeData), "var vs15WideToNarrowRanges"):]
	if strings.Contains(vs15Section, "{0x00023,") {
		t.Fatal("narrow character U+0023 should not be in vs15WideToNarrowRanges")
	}
}
