// Copyright 2026 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

import "unicode/utf8"

// Special code points used by grapheme-aware width measurement.
const (
	runeZWJ  = '\u200D' // ZERO WIDTH JOINER
	runeVS15 = '\uFE0E' // VARIATION SELECTOR-15 (text presentation)
	runeVS16 = '\uFE0F' // VARIATION SELECTOR-16 (emoji presentation)

	maxBMPRune       = 0xFFFF  // highest code point in the Basic Multilingual Plane
	minEmojiModifier = 0x1F3FB // EMOJI MODIFIER FITZPATRICK TYPE-1-2
	maxEmojiModifier = 0x1F3FF // EMOJI MODIFIER FITZPATRICK TYPE-6

	// Lowest code point in iscViramaRanges and categoryMCRanges (U+0903
	// DEVANAGARI SIGN VISARGA). Guards two binary searches for Latin text.
	minIndicCombiningRune = 0x0903
)

// WidthGraphemes returns the display width of s in a monospaced terminal, in cells,
// treating multi-codepoint emoji and combining sequences as single units.
//
// Unlike Width, which sums RuneWidth over every rune, WidthGraphemes follows the
// grapheme-aware width model of Python's wcwidth (Unicode 18.0), covering:
//
//   - emoji ZWJ sequences (UAX #29 GB11 and UTS #51);
//   - regional indicator pairs such as flags (UAX #29 GB12/13);
//   - emoji modifier sequences such as skin tones (UTS #51);
//   - variation selectors VS16 (U+FE0F) and VS15 (U+FE0E);
//   - virama and spacing combining marks in complex scripts.
//
// Control codes and invalid scalar values contribute zero width, consistent with
// RuneWidth (POSIX wcwidth returns -1 instead). ANSI escape sequences and
// terminal-specific corrections are not handled.
//
// The input is scanned once without heap allocations; single-codepoint widths
// are obtained from RuneWidth.
func WidthGraphemes(s string) int {
	total := 0
	clusterWidth := 0
	hasLastMeasured := false
	lastMeasuredRune := rune(-1)
	lastMeasuredW := 0
	prevWasVirama := false
	riUnpaired := false

	for i := 0; i < len(s); {
		var r rune
		var w int

		if b := s[i]; b < asciiLimit {
			r = rune(b)
			w = asciiWidth(b)
			i++
			riUnpaired = false
		} else {
			var size int
			r, size = utf8.DecodeRuneInString(s[i:])
			i += size
			riUnpairedBefore := riUnpaired
			riUnpaired = false

			switch {
			case r == runeZWJ: // ZWJ: join the following pictograph into this cluster.
				if prevWasVirama {
					// Keep prevWasVirama so the following consonant is absorbed
					// into the same cluster (UAX #29 GB9c).
					continue
				}

				if i < len(s) {
					_, nextSize := utf8.DecodeRuneInString(s[i:])
					i += nextSize
					lastMeasuredW = 0
				}

				prevWasVirama = false
				continue

			case r == runeVS16 && hasLastMeasured: // VS16: emoji presentation.
				if inWidthRanges(lastMeasuredRune, vs16NarrowToWideRanges) {
					clusterWidth = 2
				}

				hasLastMeasured = false
				continue

			case r == runeVS15 && hasLastMeasured: // VS15: text presentation.
				if inWidthRanges(lastMeasuredRune, vs15WideToNarrowRanges) && lastMeasuredW == 2 {
					clusterWidth = 1
				}

				hasLastMeasured = false
				continue

			case r > maxBMPRune:
				if inWidthRanges(r, regionalIndicatorRanges) {
					riUnpaired = !riUnpairedBefore
					if riUnpairedBefore {
						lastMeasuredRune = r
						continue
					}
				} else if minEmojiModifier <= r && r <= maxEmojiModifier && isEmojiZWJBase(lastMeasuredRune) {
					continue
				}
			}

			w = RuneWidth(r)
		}

		switch {
		case w > 0:
			if prevWasVirama {
				clusterWidth = 2
			} else if clusterWidth > 0 {
				total += clusterWidth
				clusterWidth = w
			} else {
				clusterWidth = w
			}

			hasLastMeasured = true
			lastMeasuredRune = r
			lastMeasuredW = w
			prevWasVirama = false

		case r >= minIndicCombiningRune && inWidthRanges(r, iscViramaRanges):
			prevWasVirama = true

		case hasLastMeasured && r >= minIndicCombiningRune && inWidthRanges(r, categoryMCRanges):
			clusterWidth = 2
			hasLastMeasured = false
			prevWasVirama = false

		default:
			prevWasVirama = false
		}
	}

	if clusterWidth > 0 {
		total += clusterWidth
	}

	return total
}

func isEmojiZWJBase(r rune) bool {
	return inWidthRanges(r, extendedPictographicRanges) || inWidthRanges(r, regionalIndicatorRanges)
}
