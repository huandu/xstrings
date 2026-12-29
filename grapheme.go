// Copyright 2026 Huan Du. All rights reserved.
// Licensed under the MIT license that can be found in the LICENSE file.

package xstrings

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
func WidthGraphemes(s string) int {
	runes := []rune(s)
	total := 0
	clusterWidth := 0
	lastMeasuredIdx := -2
	lastMeasuredRune := rune(-1)
	lastMeasuredW := 0
	prevWasVirama := false
	riUnpaired := false

	for idx := 0; idx < len(runes); idx++ {
		r := runes[idx]
		riUnpairedBefore := riUnpaired
		riUnpaired = false

		switch {
		case r == '\u200D': // ZWJ: join the following pictograph into this cluster.
			if prevWasVirama {
				// Keep prevWasVirama so the following consonant is absorbed
				// into the same cluster (UAX #29 GB9c).
				continue
			}

			if idx+1 < len(runes) {
				lastMeasuredW = 0
				idx++ // consume the joined rune as part of the cluster
			}

			prevWasVirama = false
			continue

		case r == '\uFE0F' && lastMeasuredIdx >= 0: // VS16: emoji presentation.
			if inWidthRanges(lastMeasuredRune, vs16NarrowToWideRanges) {
				clusterWidth = 2
			}

			lastMeasuredIdx = -2
			continue

		case r == '\uFE0E' && lastMeasuredIdx >= 0: // VS15: text presentation.
			if inWidthRanges(lastMeasuredRune, vs15WideToNarrowRanges) && lastMeasuredW == 2 {
				total--
			}

			lastMeasuredIdx = -2
			continue

		case r > 0xFFFF:
			if inWidthRanges(r, regionalIndicatorRanges) {
				riUnpaired = !riUnpairedBefore
				if riUnpairedBefore {
					lastMeasuredRune = r
					continue
				}
			} else if r >= 0x1F3FB && r <= 0x1F3FF && isEmojiZWJBase(lastMeasuredRune) {
				continue
			}
		}

		w := RuneWidth(r)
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

			lastMeasuredIdx = idx
			lastMeasuredRune = r
			lastMeasuredW = w
			prevWasVirama = false

		case inWidthRanges(r, iscViramaRanges):
			prevWasVirama = true

		case lastMeasuredIdx >= 0 && inWidthRanges(r, categoryMCRanges):
			clusterWidth = 2
			lastMeasuredIdx = -2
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
