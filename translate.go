// Copyright 2015 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"sort"
	"unicode"
	"unicode/utf8"
)

// noRune marks a missing pattern rune without colliding with a valid Unicode rune.
const noRune rune = -1

type runeRangeMap struct {
	FromLo rune // Lower bound of range map.
	FromHi rune // An inclusive higher bound of range map.
	ToLo   rune
	ToHi   rune
}

// runeRangeSegment is a disjoint, sorted piece of the compiled ranges.
// Overlapping ranges are resolved while building the index, with a later
// range taking precedence over an earlier one, so a lookup only needs a
// binary search instead of scanning every range.
type runeRangeSegment struct {
	lo   rune // Lower bound of the segment, inclusive.
	hi   rune // Higher bound of the segment, inclusive.
	to   rune // Translation of lo.
	step rune // How the translation changes per rune: -1, 0 or 1.
}

type runeDict struct {
	Dict [unicode.MaxASCII + 1]rune
	Set  [unicode.MaxASCII + 1]bool
}

type runeMap map[rune]rune

// Translator can translate string with pre-compiled from and to patterns.
// If a from/to pattern pair needs to be used more than once, it's recommended
// to create a Translator and reuse it.
type Translator struct {
	quickDict  *runeDict          // A quick dictionary to look up rune by index. Only available for latin runes.
	runeMap    runeMap            // Rune map for translation.
	ranges     []*runeRangeMap    // Ranges of runes, only used while compiling.
	rangeIndex []runeRangeSegment // Sorted disjoint segments built from ranges.
	mappedRune rune               // If mappedRune >= 0, all matched runes are translated to the mappedRune.
	reverted   bool               // If from pattern starts with '^', only unmatched characters will be translated.
	deletion   bool               // If to pattern is empty, all matched characters will be deleted.
	hasPattern bool
}

// NewTranslator creates new Translator through a from/to pattern pair.
func NewTranslator(from, to string) *Translator {
	tr := &Translator{}

	if from == "" {
		return tr
	}

	// A leading '^' complements the listed runes. A lone '^' complements the
	// empty set, so it matches every rune. This is an intentional xstrings
	// extension kept for compatibility.
	reverted := from[0] == '^'
	deletion := len(to) == 0

	if reverted {
		from = from[1:]
	}

	var fromStart, fromEnd, fromRangeStep rune
	var toStart, toEnd, toRangeStep rune
	var fromRangeSize, toRangeSize rune
	var singleRunes []rune

	// Read the next rune or range from the to rune pattern.
	nextToRange := func(last rune) {
		to, toStart, toEnd, toRangeStep = nextRuneRange(to, last)

		// A range whose endpoints are the same is read as a single rune without an
		// end, which also means that the pattern is exhausted. If there is more to
		// read, keep it as a range that is already at its last rune.
		if toEnd == noRune && to != "" {
			toEnd = toStart
			toRangeStep = 1
		}
	}

	// Update the to rune range.
	updateRange := func() {
		// No more rune to read in the to rune pattern.
		if toEnd == noRune {
			return
		}

		if toRangeStep == 0 {
			nextToRange(toEnd)
			return
		}

		// Current range is not empty. Consume 1 rune from start.
		if toStart != toEnd {
			toStart += toRangeStep
			return
		}

		// No more rune. Repeat the last rune.
		if to == "" {
			toEnd = noRune
			return
		}

		// Both start and end are used. Read two more runes from the to pattern.
		nextToRange(noRune)
	}

	if deletion {
		toStart = utf8.RuneError
		toEnd = noRune
	} else {
		// If from pattern is reverted, only the last rune in the to pattern will be used.
		if reverted {
			var size int

			for len(to) > 0 {
				toStart, size = utf8.DecodeRuneInString(to)
				to = to[size:]
			}

			toEnd = noRune
		} else {
			nextToRange(noRune)
		}
	}

	fromEnd = noRune

	for len(from) > 0 {
		from, fromStart, fromEnd, fromRangeStep = nextRuneRange(from, fromEnd)

		// fromStart is a single character. Just map it with a rune in the to pattern.
		if fromRangeStep == 0 {
			singleRunes = tr.addRune(fromStart, toStart, singleRunes)
			updateRange()
			continue
		}

		for toEnd != noRune && fromStart != fromEnd {
			// If mapped rune is a single character instead of a range, simply shift first
			// rune in the range.
			if toRangeStep == 0 {
				singleRunes = tr.addRune(fromStart, toStart, singleRunes)
				updateRange()
				fromStart += fromRangeStep
				// The last source rune still needs its own mapping.
				if fromStart == fromEnd {
					singleRunes = tr.addRune(fromStart, toStart, singleRunes)
					updateRange()
				}
				continue
			}

			fromRangeSize = (fromEnd - fromStart) * fromRangeStep
			toRangeSize = (toEnd - toStart) * toRangeStep

			// Not enough runes in the to pattern. Need to read more.
			if fromRangeSize > toRangeSize {
				fromStart, toStart = tr.addRuneRange(fromStart, fromStart+toRangeSize*fromRangeStep, toStart, toEnd, singleRunes)
				fromStart += fromRangeStep
				updateRange()

				// Edge case: If fromRangeSize == toRangeSize + 1, the last fromStart value needs be considered
				// as a single rune.
				if fromStart == fromEnd {
					singleRunes = tr.addRune(fromStart, toStart, singleRunes)
					updateRange()
				}

				continue
			}

			fromStart, toStart = tr.addRuneRange(fromStart, fromEnd, toStart, toStart+fromRangeSize*toRangeStep, singleRunes)
			updateRange()
			break
		}

		if fromStart == fromEnd {
			fromEnd = noRune
			continue
		}

		_, toStart = tr.addRuneRange(fromStart, fromEnd, toStart, toStart, singleRunes)
		fromEnd = noRune
	}

	if fromEnd != noRune {
		tr.addRune(fromEnd, toStart, singleRunes)
	}

	tr.reverted = reverted
	tr.deletion = deletion
	tr.mappedRune = -1
	tr.hasPattern = true

	// Translate RuneError only if in deletion or reverted mode.
	if deletion || reverted {
		tr.mappedRune = toStart
	}

	tr.rangeIndex = buildRangeIndex(tr.ranges)
	tr.ranges = nil

	return tr
}

// buildRangeIndex resolves ranges into sorted disjoint segments. When ranges
// overlap, the range added later wins, matching the previous reverse scan in
// translateRune. A sweep over range endpoints keeps this O(n log n) in the
// number of ranges instead of quadratic.
func buildRangeIndex(ranges []*runeRangeMap) []runeRangeSegment {
	if len(ranges) == 0 {
		return nil
	}

	type event struct {
		pos rune
		idx int
		add bool
	}

	events := make([]event, 0, len(ranges)*2)
	for i, rrm := range ranges {
		events = append(events, event{pos: rrm.FromLo, idx: i, add: true})
		events = append(events, event{pos: rrm.FromHi + 1, idx: i})
	}
	sort.Slice(events, func(i, j int) bool { return events[i].pos < events[j].pos })

	active := make([]bool, len(ranges))

	// Max-heap of active range indexes; the largest index is the range added
	// last and therefore the one that wins an overlap. Removed ranges are
	// discarded lazily when they reach the top.
	var heap []int
	push := func(idx int) {
		heap = append(heap, idx)
		for i := len(heap) - 1; i > 0; {
			parent := (i - 1) / 2
			if heap[parent] >= heap[i] {
				break
			}
			heap[parent], heap[i] = heap[i], heap[parent]
			i = parent
		}
	}
	winner := func() (int, bool) {
		for len(heap) > 0 {
			if active[heap[0]] {
				return heap[0], true
			}

			last := len(heap) - 1
			heap[0] = heap[last]
			heap = heap[:last]
			for i := 0; ; {
				largest := i
				if left := 2*i + 1; left < len(heap) && heap[left] > heap[largest] {
					largest = left
				}
				if right := 2*i + 2; right < len(heap) && heap[right] > heap[largest] {
					largest = right
				}
				if largest == i {
					break
				}
				heap[i], heap[largest] = heap[largest], heap[i]
				i = largest
			}
		}
		return 0, false
	}

	var segments []runeRangeSegment
	for i := 0; i < len(events); {
		pos := events[i].pos
		for i < len(events) && events[i].pos == pos {
			if events[i].add {
				active[events[i].idx] = true
				push(events[i].idx)
			} else {
				active[events[i].idx] = false
			}
			i++
		}

		if i >= len(events) {
			break
		}

		idx, ok := winner()
		if !ok {
			continue
		}

		rrm := ranges[idx]
		segment := runeRangeSegment{lo: pos, hi: events[i].pos - 1}
		switch {
		case rrm.ToLo < rrm.ToHi:
			segment.step = 1
			segment.to = rrm.ToLo + pos - rrm.FromLo
		case rrm.ToLo > rrm.ToHi:
			segment.step = -1
			segment.to = rrm.ToLo - pos + rrm.FromLo
		default:
			segment.to = rrm.ToLo
		}

		// Merge with the previous segment when the mapping is continuous.
		if n := len(segments); n > 0 {
			prev := &segments[n-1]
			if prev.hi+1 == segment.lo && prev.step == segment.step &&
				prev.to+prev.step*(segment.lo-prev.lo) == segment.to {
				prev.hi = segment.hi
				continue
			}
		}
		segments = append(segments, segment)
	}

	return segments
}

func (tr *Translator) addRune(from, to rune, singleRunes []rune) []rune {
	if from <= unicode.MaxASCII {
		if tr.quickDict == nil {
			tr.quickDict = &runeDict{}
		}

		tr.quickDict.Dict[from] = to
		tr.quickDict.Set[from] = true
	} else {
		if tr.runeMap == nil {
			tr.runeMap = make(runeMap)
		}

		tr.runeMap[from] = to
	}

	singleRunes = append(singleRunes, from)
	return singleRunes
}

func (tr *Translator) addRuneRange(fromLo, fromHi, toLo, toHi rune, singleRunes []rune) (rune, rune) {
	var r rune
	var rrm *runeRangeMap

	if fromLo < fromHi {
		rrm = &runeRangeMap{
			FromLo: fromLo,
			FromHi: fromHi,
			ToLo:   toLo,
			ToHi:   toHi,
		}
	} else {
		rrm = &runeRangeMap{
			FromLo: fromHi,
			FromHi: fromLo,
			ToLo:   toHi,
			ToHi:   toLo,
		}
	}

	// If there is any single rune conflicts with this rune range, clear single rune record.
	for _, r = range singleRunes {
		if rrm.FromLo <= r && r <= rrm.FromHi {
			if r <= unicode.MaxASCII {
				tr.quickDict.Dict[r] = 0
				tr.quickDict.Set[r] = false
			} else {
				delete(tr.runeMap, r)
			}
		}
	}

	tr.ranges = append(tr.ranges, rrm)
	return fromHi, toHi
}

func nextRuneRange(str string, last rune) (remaining string, start, end rune, rangeStep rune) {
	// Decode runes in place instead of converting the whole remaining
	// pattern to []rune on every call, which made compiling a pattern with
	// many ranges quadratic in the pattern length.
	for len(str) > 0 {
		r, size := utf8.DecodeRuneInString(str)
		str = str[size:]

		if r == '\\' {
			if len(str) == 0 {
				// A trailing backslash represents itself.
				if last == noRune {
					return "", '\\', noRune, 0
				}
				return "", last, '\\', 0
			}

			// The escaped rune is always a normal character, even if it is '-'.
			r, size = utf8.DecodeRuneInString(str)
			str = str[size:]
		} else if r == '-' {
			if len(str) == 0 {
				// A trailing dash represents itself.
				if last == noRune {
					return "", '-', noRune, 0
				}
				return "", last, '-', 0
			}

			next, nextEnd := nextLiteralRune(str)
			if last == noRune {
				// A leading dash represents itself.
				return str[nextEnd:], '-', next, 0
			}

			start = last
			end = next

			if start == end {
				// A range whose endpoints are the same is a single rune.
				return str[nextEnd:], start, noRune, 0
			}

			if start < end {
				rangeStep = 1
			} else {
				rangeStep = -1
			}

			return str[nextEnd:], start, end, rangeStep
		}

		if last != noRune {
			return str, last, r, 0
		}

		last = r
	}

	if last == noRune {
		return "", utf8.RuneError, noRune, 0
	}

	return "", last, noRune, 0
}

// nextLiteralRune returns the first rune in str after resolving one escape,
// and the byte index just after that rune. It is used to find the higher
// endpoint of a range without consuming it twice.
func nextLiteralRune(str string) (rune, int) {
	if len(str) == 0 {
		return utf8.RuneError, 0
	}

	r, size := utf8.DecodeRuneInString(str)
	if r == '\\' && size < len(str) {
		r, nextSize := utf8.DecodeRuneInString(str[size:])
		return r, size + nextSize
	}

	return r, size
}

// Translate str with a from/to pattern pair.
//
// See comment in Translate function for usage and samples.
func (tr *Translator) Translate(str string) string {
	if !tr.hasPattern || str == "" {
		return str
	}

	var r rune
	var size int
	var matched, deleted bool

	orig := str

	var output *stringBuilder

	for len(str) > 0 {
		r, size = utf8.DecodeRuneInString(str)
		r, matched, deleted = tr.translateRune(r)

		if matched && output == nil {
			output = allocBuffer(orig, str)
		}

		if output != nil && !deleted {
			if matched {
				output.WriteRune(r)
			} else {
				// An unmatched rune must be kept as is. Its original bytes are
				// copied instead of the decoded rune, so that an invalid byte
				// is not rewritten as utf8.RuneError.
				output.WriteString(str[:size])
			}
		}

		str = str[size:]
	}

	// No character is translated.
	if output == nil {
		return orig
	}

	return output.String()
}

// TranslateRune return translated rune and true if r matches the from pattern.
// If r doesn't match the pattern, original r is returned and translated is false.
func (tr *Translator) TranslateRune(r rune) (result rune, translated bool) {
	result, translated, _ = tr.translateRune(r)
	return
}

// translateRune is the internal implementation of TranslateRune.
//
// It reports whether r matches the from pattern (matched) and whether the rune
// must be dropped from the translation result (deleted). deleted is true only
// when r matches a from pattern which has an empty to pattern, i.e. the rune is
// removed by Delete or by Translate with an empty to pattern.
//
// The two flags can't be folded into the returned rune: utf8.RuneError is a
// valid rune value which can be a translation result as well.
func (tr *Translator) translateRune(r rune) (result rune, matched, deleted bool) {
	if !utf8.ValidRune(r) {
		return r, false, false
	}

	switch {
	case tr.quickDict != nil:
		if r <= unicode.MaxASCII {
			if tr.quickDict.Set[r] {
				result = tr.quickDict.Dict[r]
				matched = true

				if tr.mappedRune >= 0 {
					result = tr.mappedRune
				}

				break
			}
		}

		fallthrough

	case tr.runeMap != nil:
		var ok bool

		if result, ok = tr.runeMap[r]; ok {
			matched = true

			if tr.mappedRune >= 0 {
				result = tr.mappedRune
			}

			break
		}

		fallthrough

	default:
		segments := tr.rangeIndex
		i := sort.Search(len(segments), func(i int) bool {
			return segments[i].lo > r
		}) - 1

		if i >= 0 && r <= segments[i].hi {
			matched = true

			if tr.mappedRune >= 0 {
				result = tr.mappedRune
			} else {
				result = segments[i].to + segments[i].step*(r-segments[i].lo)
			}
		}
	}

	if tr.reverted {
		if !matched {
			result = tr.mappedRune
		}

		matched = !matched
	}

	if !matched {
		result = r
	}

	deleted = matched && tr.deletion

	return
}

// HasPattern returns true if Translator has one pattern at least.
func (tr *Translator) HasPattern() bool {
	return tr.hasPattern
}

// Translate str with the characters defined in from replaced by characters defined in to.
//
// From and to are patterns representing a set of characters. Pattern is defined as following.
//
// Special characters:
//
//  1. '-' between two runes means a range of runes, e.g.
//     "a-z" means all characters from 'a' to 'z' inclusive;
//     "z-a" means all characters from 'z' to 'a' inclusive.
//     A leading or trailing '-' represents itself.
//  2. '^' as first character means a set of all runes except those listed, e.g.
//     "^a-z" means all characters except 'a' to 'z' inclusive.
//     A lone '^' complements the empty set and therefore matches every rune;
//     this is an xstrings extension kept for compatibility.
//  3. '\\' escapes special characters. A trailing '\\' represents itself.
//
// Normal character represents itself, e.g. "abc" is a set including 'a', 'b' and 'c'.
//
// Translate will try to find a 1:1 mapping from from to to.
// If to is smaller than from, last rune in to will be used to map "out of range" characters in from.
//
// Note that '^' only works in the from pattern. It will be considered as a normal character in the to pattern.
//
// If the to pattern is an empty string, Translate works exactly the same as Delete.
//
// xstrings intentionally keeps the following extensions, which are not all
// supported by the reference implementations:
//
//   - A descending range such as "z-a" walks from 'z' down to 'a'.
//   - A lone "^" complements the empty set and therefore matches every rune.
//   - A range whose endpoints are the same maps a single rune.
//   - A pattern made only of dashes, such as "---", targets the literal '-'.
//
// Samples:
//
//	Translate("hello", "aeiou", "12345")    => "h2ll4"
//	Translate("hello", "a-z", "A-Z")        => "HELLO"
//	Translate("hello", "z-a", "a-z")        => "svool"
//	Translate("hello", "aeiou", "*")        => "h*ll*"
//	Translate("hello", "^l", "*")           => "**ll*"
//	Translate("hello ^ world", `\^lo`, "*") => "he*** * w*r*d"
func Translate(str, from, to string) string {
	tr := NewTranslator(from, to)
	return tr.Translate(str)
}

// Delete runes in str matching the pattern.
// Pattern is defined in Translate function.
//
// Samples:
//
//	Delete("hello", "aeiou") => "hll"
//	Delete("hello", "a-k")   => "llo"
//	Delete("hello", "^a-k")  => "he"
func Delete(str, pattern string) string {
	tr := NewTranslator(pattern, "")
	return tr.Translate(str)
}

// Count how many runes in str match the pattern.
// Pattern is defined in Translate function.
//
// Samples:
//
//	Count("hello", "aeiou") => 3
//	Count("hello", "a-k")   => 3
//	Count("hello", "^a-k")  => 2
func Count(str, pattern string) int {
	if pattern == "" || str == "" {
		return 0
	}

	var r rune
	var size int
	var matched bool

	tr := NewTranslator(pattern, "")
	cnt := 0

	for len(str) > 0 {
		r, size = utf8.DecodeRuneInString(str)
		str = str[size:]

		if _, matched = tr.TranslateRune(r); matched {
			cnt++
		}
	}

	return cnt
}

// Squeeze deletes adjacent repeated runes in str.
// If pattern is not empty, only runes matching the pattern will be squeezed.
//
// Samples:
//
//	Squeeze("hello", "")             => "helo"
//	Squeeze("hello", "m-z")          => "hello"
//	Squeeze("hello   world", " ")    => "hello world"
func Squeeze(str, pattern string) string {
	var r rune
	var lastBytes string
	var size int
	var skipSqueeze, matched bool
	var tr *Translator
	var output *stringBuilder

	orig := str

	if len(pattern) > 0 {
		tr = NewTranslator(pattern, "")
	}

	for len(str) > 0 {
		r, size = utf8.DecodeRuneInString(str)

		// Compare the original bytes instead of decoded runes: distinct
		// invalid bytes all decode to utf8.RuneError, but they are not
		// repeated runes and must not be squeezed.
		if lastBytes != "" && str[:size] == lastBytes && !skipSqueeze {
			if tr != nil {
				if _, matched = tr.TranslateRune(r); !matched {
					skipSqueeze = true
				}
			}

			if output == nil {
				output = allocBuffer(orig, str)
			}

			if skipSqueeze {
				output.WriteString(str[:size])
			}
		} else {
			if output != nil {
				output.WriteString(str[:size])
			}

			lastBytes = str[:size]
			skipSqueeze = false
		}

		str = str[size:]
	}

	if output == nil {
		return orig
	}

	return output.String()
}
