// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import (
	"math/rand"
	"strings"
	"testing"
	"unicode"
)

// testFromRange is one range in the from pattern. Ranges are added in slice
// order, so a later range wins whenever ranges overlap.
type testFromRange struct {
	lo, hi rune
}

// testToRange is one range in the to pattern. The to pattern is consumed
// sequentially as from ranges are compiled, independently of overlaps.
type testToRange struct {
	lo, hi rune
}

func formatTestFromRanges(specs []testFromRange) string {
	var b strings.Builder
	for _, s := range specs {
		b.WriteRune(s.lo)
		b.WriteByte('-')
		b.WriteRune(s.hi)
	}
	return b.String()
}

func formatTestToRanges(specs []testToRange) string {
	var b strings.Builder
	for _, s := range specs {
		b.WriteRune(s.lo)
		b.WriteByte('-')
		b.WriteRune(s.hi)
	}
	return b.String()
}

// expandTestToRanges returns the flat rune sequence produced by the to range
// pattern, repeating the last rune if the pattern is shorter than needed.
func expandTestToRanges(specs []testToRange, n int) []rune {
	var out []rune
	for _, s := range specs {
		switch {
		case s.lo < s.hi:
			for r := s.lo; r <= s.hi; r++ {
				out = append(out, r)
			}
		case s.lo > s.hi:
			for r := s.lo; r >= s.hi; r-- {
				out = append(out, r)
			}
		default:
			out = append(out, s.lo)
		}
	}
	if len(out) == 0 {
		return nil
	}
	for len(out) < n {
		out = append(out, out[len(out)-1])
	}
	return out[:n]
}

// referenceTranslateRanges implements the documented "later range wins" rule
// with a direct reverse scan, independent of the compiled segment index. It
// maps each from range to the corresponding slice of the expanded to pattern.
func referenceTranslateRanges(input string, from []testFromRange, to []testToRange) string {
	var total int
	for _, s := range from {
		total += int(s.hi - s.lo + 1)
	}
	toRunes := expandTestToRanges(to, total)

	mappings := make([][]rune, len(from))
	offset := 0
	for i, s := range from {
		length := int(s.hi - s.lo + 1)
		mappings[i] = toRunes[offset : offset+length]
		offset += length
	}

	var out strings.Builder
	for _, r := range input {
		mapped := r
		for i := len(from) - 1; i >= 0; i-- {
			s := from[i]
			if s.lo <= r && r <= s.hi {
				mapped = mappings[i][r-s.lo]
				break
			}
		}
		out.WriteRune(mapped)
	}
	return out.String()
}

func TestTranslatorRangeIndexEdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		from  []testFromRange
		to    []testToRange
		want  string
	}{
		{
			// Later range starts earlier than earlier ranges: exercises heap
			// sift-up when a smaller index is pushed under a larger parent.
			name:  "later range starts earliest",
			input: "abcdxyz",
			from:  []testFromRange{{'b', 'z'}, {'c', 'y'}, {'a', 'x'}},
			to:    []testToRange{{'1', '9'}, {'m', 'u'}, {'A', 'I'}},
			want:  "IIIIIIG",
		},
		{
			// Nested ranges whose later ranges end first: exercises heap
			// sift-down as winning ranges expire.
			name:  "nested ranges ending in reverse order",
			input: "abcdefghijklmnopqrstuvwxyz",
			from:  []testFromRange{{'a', 'z'}, {'b', 'y'}, {'c', 'x'}, {'d', 'w'}},
			to:    []testToRange{{'A', 'U'}, {'A', 'X'}, {'A', 'V'}, {'A', 'T'}},
			want:  "AFFFGHIJKLMNOPQRSTTTTTTEEE",
		},
		{
			// An earlier range starts after the others, and later ranges end
			// earlier: exercises both heap sift-up and sift-down.
			name:  "earlier range starts after nested ranges",
			input: "abcdefghijklmnopqrstuvwxyz",
			from:  []testFromRange{{'f', 'z'}, {'b', 'y'}, {'c', 'x'}, {'d', 'w'}, {'e', 'v'}},
			to:    []testToRange{{'A', 'U'}, {'A', 'X'}, {'A', 'V'}, {'A', 'T'}, {'A', 'R'}},
			want:  "aAAAABCDEFGHIJKLMNOPQRTVXU",
		},
		{
			// Winner handoff between adjacent ascending ranges with a
			// continuous mapping: exercises adjacent segment merging.
			name:  "adjacent ascending continuous mapping",
			input: "abcdef",
			from:  []testFromRange{{'a', 'c'}, {'d', 'f'}},
			to:    []testToRange{{'A', 'C'}, {'D', 'F'}},
			want:  "ABCDEF",
		},
		{
			// Continuous mapping across a winner handoff with descending to
			// ranges: exercises segment merging with negative step.
			name:  "adjacent descending continuous mapping",
			input: "abcd",
			from:  []testFromRange{{'a', 'b'}, {'c', 'd'}},
			to:    []testToRange{{'5', '4'}, {'3', '2'}},
			want:  "5432",
		},
		{
			// A from range ending at unicode.MaxRune must not overflow the
			// exclusive endpoint FromHi+1 used by the sweep.
			name:  "max rune upper bound",
			input: string([]rune{unicode.MaxRune - 2, unicode.MaxRune - 1, unicode.MaxRune, 'a'}),
			from:  []testFromRange{{unicode.MaxRune - 2, unicode.MaxRune}},
			to:    []testToRange{{0x100, 0x102}},
			want:  string([]rune{0x100, 0x101, 0x102, 'a'}),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			from, to := formatTestFromRanges(c.from), formatTestToRanges(c.to)
			if got := referenceTranslateRanges(c.input, c.from, c.to); got != c.want {
				t.Fatalf("reference model disagrees with expected value: %q != %q", got, c.want)
			}
			if got := Translate(c.input, from, to); got != c.want {
				t.Errorf("Translate(%q, %q, %q) = %q, want %q", c.input, from, to, got, c.want)
			}
			tr := NewTranslator(from, to)
			for _, r := range c.input {
				got, _, _ := tr.translateRune(r)
				want := []rune(referenceTranslateRanges(string(r), c.from, c.to))[0]
				if got != want {
					t.Errorf("translateRune(%U) = %U, want %U", r, got, want)
				}
			}
		})
	}
}

func TestTranslatorRangeIndexDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(20261228))
	const iterations = 300

	for iter := 0; iter < iterations; iter++ {
		n := 1 + rng.Intn(24)
		fromSpecs := make([]testFromRange, n)
		var toSpecs []testToRange
		var inputRunes []rune
		toLen := 0

		for i := 0; i < n; i++ {
			lo := rune(0x100 + rng.Intn(1200))
			hi := lo + rune(1+rng.Intn(20))
			fromSpecs[i] = testFromRange{lo: lo, hi: hi}
			inputRunes = append(inputRunes, lo, hi, lo+(hi-lo)/2)

			toLo := rune(0x4000 + rng.Intn(1200))
			span := hi - lo
			toHi := toLo + span
			if rng.Intn(2) == 0 {
				toHi = toLo - span
			}
			toSpecs = append(toSpecs, testToRange{lo: toLo, hi: toHi})
			toLen += int(span + 1)
		}
		// Sometimes provide a shorter to pattern to also cover last-rune repeat.
		if rng.Intn(4) == 0 && toLen > 2 {
			toSpecs = toSpecs[:1]
		}
		inputRunes = append(inputRunes, 'a', 'z', 0x0F, 0x2000)
		rng.Shuffle(len(inputRunes), func(i, j int) { inputRunes[i], inputRunes[j] = inputRunes[j], inputRunes[i] })
		input := string(inputRunes)

		from, to := formatTestFromRanges(fromSpecs), formatTestToRanges(toSpecs)
		want := referenceTranslateRanges(input, fromSpecs, toSpecs)
		tr := NewTranslator(from, to)
		if got := tr.Translate(input); got != want {
			t.Fatalf("iteration %d: Translate(%q, %q, %q) = %q, want %q",
				iter, input, from, to, got, want)
		}
		// Reusing the compiled translator must give the same result.
		if got := tr.Translate(input); got != want {
			t.Fatalf("iteration %d: reused Translator.Translate = %q, want %q", iter, got, want)
		}
	}
}
