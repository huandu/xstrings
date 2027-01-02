// Copyright 2015 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"strings"
	"unicode/utf8"
)

// Reverse reverses the runes in str, treating each invalid UTF-8 byte as a
// separate unit. Reordered bytes can form a valid rune, so reversing twice
// may not restore the original string if it contains invalid UTF-8.
func Reverse(str string) string {
	buf := make([]byte, len(str))
	tail := len(str)
	for len(str) > 0 {
		if str[0] < utf8.RuneSelf {
			tail--
			buf[tail] = str[0]
			str = str[1:]
			continue
		}
		_, size := utf8.DecodeRuneInString(str)
		tail -= size
		copy(buf[tail:], str[:size])
		str = str[size:]
	}
	return string(buf)
}

// Slice a string by rune.
//
// Start must satisfy 0 <= start <= rune length.
//
// End can be positive, zero or negative.
// If end >= 0, start and end must satisfy start <= end <= rune length.
// If end < 0, it means slice to the end of string.
//
// Otherwise, Slice will panic as out of range.
func Slice(str string, start, end int) string {
	var startPos, endPos int

	origin := str

	if start < 0 || end > len(str) || (end >= 0 && start > end) {
		panic("out of range")
	}

	if end >= 0 {
		end -= start
	}

	pos := -1
	for i := range str {
		if start == 0 {
			pos = i
			break
		}
		start--
	}
	if start > 0 {
		panic("out of range")
	}
	if pos < 0 {
		pos = len(str)
	}
	startPos = pos

	if end < 0 {
		return origin[startPos:]
	}

	str = str[startPos:]
	pos = -1
	for i := range str {
		if end == 0 {
			pos = i
			break
		}
		end--
	}
	if end > 0 {
		panic("out of range")
	}
	if pos < 0 {
		pos = len(str)
	}
	endPos = startPos + pos

	return origin[startPos:endPos]
}

// Partition splits a string by sep into three parts.
// The return value is a slice of strings with head, match and tail.
//
// If str contains sep, for example "hello" and "l", Partition returns
//
//	"he", "l", "lo"
//
// If str doesn't contain sep, for example "hello" and "x", Partition returns
//
//	"hello", "", ""
func Partition(str, sep string) (head, match, tail string) {
	index := strings.Index(str, sep)

	if index == -1 {
		head = str
		return
	}

	head = str[:index]
	match = str[index : index+len(sep)]
	tail = str[index+len(sep):]
	return
}

// LastPartition splits a string by last instance of sep into three parts.
// The return value is a slice of strings with head, match and tail.
//
// If str contains sep, for example "hello" and "l", LastPartition returns
//
//	"hel", "l", "o"
//
// If str doesn't contain sep, for example "hello" and "x", LastPartition returns
//
//	"", "", "hello"
func LastPartition(str, sep string) (head, match, tail string) {
	index := strings.LastIndex(str, sep)

	if index == -1 {
		tail = str
		return
	}

	head = str[:index]
	match = str[index : index+len(sep)]
	tail = str[index+len(sep):]
	return
}

// Insert src into dst at given rune index.
// Index is counted by runes instead of bytes.
//
// If index is out of range of dst, panic with out of range.
func Insert(dst, src string, index int) string {
	suffix := Slice(dst, index, -1)
	return dst[:len(dst)-len(suffix)] + src + suffix
}

// Scrub replaces invalid UTF-8 bytes and valid U+FFFD replacement characters in str with repl.
// A consecutive run of invalid bytes or U+FFFD characters is replaced only once.
//
// Samples:
//
//	Scrub("a\uFFFDb", "?")       => "a?b"
//	Scrub("a\uFFFD\uFFFDb", "?") => "a?b"
func Scrub(str, repl string) string {
	var buf *stringBuilder
	var r rune
	var size, pos int
	var hasError bool

	origin := str

	for len(str) > 0 {
		r, size = utf8.DecodeRuneInString(str)

		if r == utf8.RuneError {
			if !hasError {
				if buf == nil {
					buf = &stringBuilder{}
				}

				buf.WriteString(origin[:pos])
				hasError = true
			}
		} else if hasError {
			hasError = false
			buf.WriteString(repl)

			origin = origin[pos:]
			pos = 0
		}

		pos += size
		str = str[size:]
	}

	if buf != nil {
		if hasError {
			buf.WriteString(repl)
		} else {
			buf.WriteString(origin)
		}
		return buf.String()
	}

	// No invalid byte.
	return origin
}

// WordSplit splits a string into words. Returns a slice of words.
// If there is no word in a string, return nil.
//
// A word consists of Unicode letters, excluding Han ideographs.
// It may also contain ASCII apostrophes and hyphens, but cannot start with them.
// The classification does not use the system locale.
func WordSplit(str string) []string {
	var word string
	var words []string
	var r rune
	var size, pos int

	inWord := false

	for len(str) > 0 {
		r, size = utf8.DecodeRuneInString(str)

		switch {
		case isAlphabet(r):
			if !inWord {
				inWord = true
				word = str
				pos = 0
			}

		case inWord && (r == '\'' || r == '-'):
			// Still in word.

		default:
			if inWord {
				inWord = false
				words = append(words, word[:pos])
			}
		}

		pos += size
		str = str[size:]
	}

	if inWord {
		words = append(words, word[:pos])
	}

	return words
}
