// Copyright 2015 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

//go:generate go run ./internal/genwidth

import (
	"unicode"
	"unicode/utf8"
)

// Len returns str's utf8 rune length.
func Len(str string) int {
	return utf8.RuneCountInString(str)
}

// WordCount returns number of words in a string.
//
// A word consists of Unicode letters, excluding Han ideographs.
// It may also contain ASCII apostrophes and hyphens, but cannot start with them.
// The classification does not use the system locale.
func WordCount(str string) int {
	var n int

	inWord := false

	for _, r := range str {
		switch {
		case isAlphabet(r):
			if !inWord {
				inWord = true
				n++
			}

		case inWord && (r == '\'' || r == '-'):
			// Still in word.

		default:
			inWord = false
		}
	}

	return n
}

// Checks r is a letter but not a CJK ideograph.
func isAlphabet(r rune) bool {
	// Latin-1 contains no Han ideographs.
	return unicode.IsLetter(r) && (r <= unicode.MaxLatin1 || !unicode.Is(unicode.Han, r))
}

// Width-related code point boundaries shared by Width, RuneWidth and
// WidthGraphemes.
const (
	asciiLimit          = 0x80
	asciiPrintableStart = 0x20
	asciiDelete         = 0x7f
	c1ControlStart      = 0xa0
)

// asciiWidth returns the width of a single ASCII byte, shared by RuneWidth and
// WidthGraphemes. Control codes (including NUL and DEL) have width 0.
func asciiWidth(b byte) int {
	if b >= asciiPrintableStart && b < asciiDelete {
		return 1
	}

	return 0
}

// Width returns the display width of str in a monospaced terminal, in cells.
//
// It is the sum of RuneWidth over all runes in str. Width is not grapheme
// cluster aware: multi-rune sequences such as emoji ZWJ sequences, flags,
// skin tone modifiers and variation selectors are measured rune by rune and
// will over- or under-count their terminal cell width. Use WidthGraphemes for
// strings that may contain complex emoji or combining sequences.
func Width(str string) int {
	n := 0
	for _, r := range str {
		n += RuneWidth(r)
	}

	return n
}

// RuneWidth returns the display width of r in a monospaced terminal, in cells.
//
// The width tables are generated from Python's wcwidth package
// (https://github.com/jquast/wcwidth, Unicode 18.0), which derives them from
// Unicode's Default_Ignorable_Code_Point, Grapheme_Extend, General_Category
// and East_Asian_Width properties. Fonts and terminal emulators may differ.
//
// RuneWidth returns 0 for values that are not valid Unicode scalar values,
// C0/C1 control codes, default-ignorable code points, combining marks and
// other characters in the wcwidth zero-width table; 2 for East Asian Wide or
// Fullwidth characters and regional indicators; and 1 for everything else,
// including East Asian Ambiguous characters.
//
// Unlike POSIX wcwidth(), invalid scalar values and control codes return 0
// instead of -1 so that Width and ExpandTabs never produce negative column
// counts. U+00AD SOFT HYPHEN and the 13 Prepended_Concatenation_Mark format
// characters keep width 1, as required by the Unicode standard.
func RuneWidth(r rune) int {
	if !utf8.ValidRune(r) {
		return 0
	}

	// Fast path for ASCII.
	if r < asciiLimit {
		return asciiWidth(byte(r))
	}

	// POSIX wcwidth() returns -1 for C0/C1 control codes; xstrings uses 0.
	if r < c1ControlStart {
		return 0
	}

	if inWidthRanges(r, zeroWidthRanges) {
		return 0
	}

	if inWidthRanges(r, wideEastAsianRanges) {
		return 2
	}

	return 1
}
