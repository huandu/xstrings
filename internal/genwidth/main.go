// Command genwidth generates width_table.go and width_grapheme_table.go from
// the official Unicode Character Database files.
//
// The table derivation rules are ported from jquast/wcwidth's generate.py:
// https://github.com/jquast/wcwidth/blob/master/bin/generate.py
//
// The MIT License (MIT)
//
// Copyright (c) 2014 Jeff Quast <contact@jeffquast.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// Markus Kuhn -- 2007-05-26 (Unicode 5.0)
//
// Permission to use, copy, modify, and distribute this software
// for any purpose and without fee is hereby granted. The author
// disclaims all warranties with regard to this software.
package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	ucdBaseURL         = "https://www.unicode.org/Public/"
	unicodeVersion     = "18.0.0"
	legacyEmojiVersion = "12.0"
	maxCodePoint       = 0x110000
)

type widthRange struct {
	first, last int
}

type codepointSet struct {
	bits []bool
}

func newSet() *codepointSet {
	return &codepointSet{bits: make([]bool, maxCodePoint)}
}

func (s *codepointSet) add(cp int) {
	if cp >= 0 && cp < maxCodePoint {
		s.bits[cp] = true
	}
}

func (s *codepointSet) addRange(lo, hi int) {
	if lo < 0 {
		lo = 0
	}

	if hi >= maxCodePoint {
		hi = maxCodePoint - 1
	}

	for cp := lo; cp <= hi; cp++ {
		s.bits[cp] = true
	}
}

func (s *codepointSet) remove(cp int) {
	if cp >= 0 && cp < maxCodePoint {
		s.bits[cp] = false
	}
}

func (s *codepointSet) removeRange(lo, hi int) {
	if lo < 0 {
		lo = 0
	}

	if hi >= maxCodePoint {
		hi = maxCodePoint - 1
	}

	for cp := lo; cp <= hi; cp++ {
		s.bits[cp] = false
	}
}

func (s *codepointSet) union(other *codepointSet) {
	for cp, v := range other.bits {
		if v {
			s.bits[cp] = true
		}
	}
}

func (s *codepointSet) difference(other *codepointSet) {
	for cp, v := range other.bits {
		if v {
			s.bits[cp] = false
		}
	}
}

func (s *codepointSet) intersect(other *codepointSet) {
	for cp, v := range s.bits {
		if v && !other.bits[cp] {
			s.bits[cp] = false
		}
	}
}

func (s *codepointSet) ranges() []widthRange {
	var ranges []widthRange
	inRange := false
	start := 0

	for cp, v := range s.bits {
		if v && !inRange {
			start = cp
			inRange = true
		} else if !v && inRange {
			ranges = append(ranges, widthRange{start, cp - 1})
			inRange = false
		}
	}

	if inRange {
		ranges = append(ranges, widthRange{start, maxCodePoint - 1})
	}

	return ranges
}

type fetcher struct {
	client *http.Client
	cache  map[string]string
}

func newFetcher() *fetcher {
	return &fetcher{
		client: &http.Client{Timeout: 60 * time.Second},
		cache:  make(map[string]string),
	}
}

func ucdFile(name string) string {
	return unicodeVersion + "/ucd/" + name
}

// fetch downloads a Unicode data file once and caches its contents.
func (f *fetcher) fetch(path string) string {
	if source, ok := f.cache[path]; ok {
		return source
	}

	url := ucdBaseURL + path
	resp, err := f.client.Get(url)
	if err != nil {
		panic(fmt.Sprintf("fetch %s: %v", url, err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("fetch %s: %s", url, resp.Status))
	}

	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("read %s: %v", url, err))
	}

	source := string(data)
	f.cache[path] = source
	return source
}

func parseHex(s string) int {
	v, err := strconv.ParseInt(s, 16, 32)
	if err != nil {
		panic(fmt.Sprintf("invalid hex code point %q: %v", s, err))
	}
	return int(v)
}

type tableEntry struct {
	first, last int // inclusive
	properties  []string
	comment     string
}

// parseUnicodeTable parses UCD semicolon-separated property files (UAX #44).
func parseUnicodeTable(source string) []tableEntry {
	var entries []tableEntry

	for _, line := range strings.Split(source, "\n") {
		parts := strings.SplitN(line, "#", 2)
		fields := strings.Split(parts[0], ";")
		code := strings.TrimSpace(fields[0])
		if code == "" {
			continue
		}

		var first, last int
		if strings.Contains(code, "..") {
			bounds := strings.SplitN(code, "..", 2)
			first, last = parseHex(strings.TrimSpace(bounds[0])), parseHex(strings.TrimSpace(bounds[1]))
		} else {
			first, last = parseHex(code), parseHex(code)
		}

		var props []string
		for _, field := range fields[1:] {
			props = append(props, strings.TrimSpace(field))
		}

		comment := ""
		if len(parts) == 2 {
			comment = parts[1]
		}

		entries = append(entries, tableEntry{first, last, props, comment})
	}

	return entries
}

// categoryWidthSet mirrors wcwidth's TableEntry.parse_width_category_values:
// width 0 selects Me/Mn/Mc/Cf/Zl/Zp, width 2 selects W/F plus Sk emoji
// modifiers and fullwidth symbols.
func categoryWidthSet(source string, width int) *codepointSet {
	set := newSet()

	for _, e := range parseUnicodeTable(source) {
		if len(e.properties) == 0 {
			continue
		}

		match := false
		switch e.properties[0] {
		case "Sk":
			if strings.Contains(e.comment, "EMOJI MODIFIER") || strings.Contains(e.comment, "FULLWIDTH") {
				match = width == 2
			} else {
				match = width == 1
			}
		case "Me", "Mn", "Mc", "Cf", "Zl", "Zp":
			match = width == 0
		case "W", "F":
			match = width == 2
		default:
			match = width == 1
		}

		if match {
			set.addRange(e.first, e.last)
		}
	}

	return set
}

// categorySet selects all code points with the given General_Category value.
func categorySet(source, category string) *codepointSet {
	set := newSet()

	for _, e := range parseUnicodeTable(source) {
		if len(e.properties) > 0 && e.properties[0] == category {
			set.addRange(e.first, e.last)
		}
	}

	return set
}

// propertySet selects all code points whose property field equals value.
// For DerivedCoreProperties, PropList, GraphemeBreakProperty, emoji-data and
// IndicSyllabicCategory the property is the second semicolon-separated field.
func propertySet(source, value string) *codepointSet {
	set := newSet()

	for _, line := range strings.Split(source, "\n") {
		parts := strings.SplitN(line, "#", 2)
		fields := strings.Split(parts[0], ";")
		if len(fields) < 2 || strings.TrimSpace(fields[1]) != value {
			continue
		}

		code := strings.TrimSpace(fields[0])
		if strings.Contains(code, "..") {
			bounds := strings.SplitN(code, "..", 2)
			set.addRange(parseHex(strings.TrimSpace(bounds[0])), parseHex(strings.TrimSpace(bounds[1])))
		} else {
			set.add(parseHex(code))
		}
	}

	return set
}

// vsSet parses emoji-variation-sequences.txt for code points preceding selector.
func vsSet(source, selector string) *codepointSet {
	set := newSet()

	for _, line := range strings.Split(source, "\n") {
		parts := strings.SplitN(line, "#", 2)
		fields := strings.Split(parts[0], ";")
		if len(fields) == 0 {
			continue
		}

		cps := strings.Fields(fields[0])
		if len(cps) == 2 && cps[1] == selector {
			set.add(parseHex(cps[0]))
		}
	}

	return set
}

func hangulJamoZeroWidth() *codepointSet {
	set := newSet()
	set.addRange(0x1160, 0x11FF) // Jungseong Filler .. Jongseong Ssangnieun
	set.addRange(0xD7B0, 0xD7FF) // Jungseong O-Yeo .. Hangul Jamo Extended-B end
	return set
}

func writeTable(buf *bytes.Buffer, name string, ranges []widthRange) {
	fmt.Fprintf(buf, "var %s = []widthRange{\n", name)
	for _, r := range ranges {
		fmt.Fprintf(buf, "\t{0x%05X, 0x%05X},\n", r.first, r.last)
	}
	buf.WriteString("}\n\n")
}

func writeFile(path, header string, tables []struct {
	name   string
	ranges []widthRange
}) {
	var buf bytes.Buffer
	buf.WriteString(header)

	for _, table := range tables {
		writeTable(&buf, table.name, table.ranges)
	}

	data := strings.TrimRight(buf.String(), "\n") + "\n"
	if err := ioutil.WriteFile(path, []byte(data), 0644); err != nil {
		panic(err)
	}
}

func main() {
	f := newFetcher()

	dgc := f.fetch(ucdFile("extracted/DerivedGeneralCategory.txt"))
	eaw := f.fetch(ucdFile("EastAsianWidth.txt"))
	dcp := f.fetch(ucdFile("DerivedCoreProperties.txt"))
	propList := f.fetch(ucdFile("PropList.txt"))
	graphemeBreak := f.fetch(ucdFile("auxiliary/GraphemeBreakProperty.txt"))
	emojiData := f.fetch(ucdFile("emoji/emoji-data.txt"))
	emojiVS := f.fetch(ucdFile("emoji/emoji-variation-sequences.txt"))
	legacyVS := f.fetch("emoji/" + legacyEmojiVersion + "/emoji-variation-sequences.txt")
	indicSyllabic := f.fetch(ucdFile("IndicSyllabicCategory.txt"))

	zeroGC := categoryWidthSet(dgc, 0)
	wideGC := categoryWidthSet(dgc, 2)
	defaultIgnorable := propertySet(dcp, "Default_Ignorable_Code_Point")
	hangulJamo := hangulJamoZeroWidth()

	// ZERO_WIDTH: zero-width categories + NULL + Hangul Jamo V/T + Default_Ignorable,
	// excluding U+115F (Hangul Choseong Filler), U+00AD (Soft Hyphen),
	// Prepended_Concatenation_Mark, and standalone Fitzpatrick modifiers.
	zeroWidth := categoryWidthSet(dgc, 0)
	zeroWidth.add(0)
	zeroWidth.union(hangulJamo)
	zeroWidth.union(defaultIgnorable)
	zeroWidth.remove(0x115F)
	zeroWidth.remove(0x00AD)
	zeroWidth.difference(propertySet(propList, "Prepended_Concatenation_Mark"))
	zeroWidth.removeRange(0x1F3FB, 0x1F3FF)

	// WIDE_EASTASIAN: East Asian Width W/F, minus zero-width categories,
	// Hangul Jamo V/T and Default_Ignorable (except U+115F), plus Sk wide
	// symbols and Regional Indicator symbols.
	wideEastAsian := categoryWidthSet(eaw, 2)
	wideEastAsian.difference(zeroGC)
	wideEastAsian.difference(hangulJamo)
	diForWide := propertySet(dcp, "Default_Ignorable_Code_Point")
	diForWide.remove(0x115F)
	wideEastAsian.difference(diForWide)
	wideEastAsian.union(wideGC)
	wideEastAsian.addRange(0x1F1E6, 0x1F1FF)

	// Grapheme-cluster tables used by WidthGraphemes.
	extendedPictographic := propertySet(emojiData, "Extended_Pictographic")
	regionalIndicator := propertySet(graphemeBreak, "Regional_Indicator")
	iscVirama := propertySet(indicSyllabic, "Virama")
	iscVirama.union(propertySet(indicSyllabic, "Invisible_Stacker"))
	categoryMC := categorySet(dgc, "Mc")

	vs16 := vsSet(emojiVS, "FE0F")
	vs16.union(vsSet(legacyVS, "FE0F"))
	vs16.difference(wideEastAsian)

	vs15 := vsSet(emojiVS, "FE0E")
	vs15.union(vsSet(legacyVS, "FE0E"))
	vs15.intersect(wideEastAsian)

	writeFile("width_table.go", `// Code generated by go generate ./internal/genwidth; DO NOT EDIT.
// Source: Unicode `+unicodeVersion+` UCD (DerivedGeneralCategory, DerivedCoreProperties,
//   PropList, EastAsianWidth); rules follow github.com/jquast/wcwidth.

package xstrings

import "sort"

type widthRange struct {
	first, last rune
}

// inWidthRanges reports whether r falls in any range of the sorted ranges.
func inWidthRanges(r rune, ranges []widthRange) bool {
	i := sort.Search(len(ranges), func(i int) bool {
		return ranges[i].last >= r
	})
	return i < len(ranges) && ranges[i].first <= r
}

`, []struct {
		name   string
		ranges []widthRange
	}{
		{"zeroWidthRanges", zeroWidth.ranges()},
		{"wideEastAsianRanges", wideEastAsian.ranges()},
	})

	writeFile("width_grapheme_table.go", `// Code generated by go generate ./internal/genwidth; DO NOT EDIT.
// Source: Unicode `+unicodeVersion+` UCD (emoji-data, GraphemeBreakProperty,
//   IndicSyllabicCategory, DerivedGeneralCategory, emoji-variation-sequences)
//   and Unicode Emoji `+legacyEmojiVersion+` emoji-variation-sequences;
//   rules follow github.com/jquast/wcwidth.

package xstrings

`, []struct {
		name   string
		ranges []widthRange
	}{
		{"extendedPictographicRanges", extendedPictographic.ranges()},
		{"regionalIndicatorRanges", regionalIndicator.ranges()},
		{"iscViramaRanges", iscVirama.ranges()},
		{"categoryMCRanges", categoryMC.ranges()},
		{"vs16NarrowToWideRanges", vs16.ranges()},
		{"vs15WideToNarrowRanges", vs15.ranges()},
	})
}
