package ui

import "slices"

// How large the review screen draws the glyph: large (a band the full
// width and half the height, growing with the window), or medium and small
// (a card as wide as the answer box, its height capped, the glyph and
// answer box placed as one column a third of the way down).
const (
	glyphLarge  = "large"
	glyphMedium = "medium"
	glyphSmall  = "small"
)

// GlyphSizes are the sizes SetGlyphSize takes; DefaultGlyphSize is the
// app's.
var (
	GlyphSizes       = []string{glyphLarge, glyphMedium, glyphSmall}
	DefaultGlyphSize = glyphLarge
	glyphSize        = DefaultGlyphSize
)

// SetGlyphSize sets how large review glyphs are drawn; it reports false
// (and changes nothing) for an unknown size.
func SetGlyphSize(s string) bool {
	if !slices.Contains(GlyphSizes, s) {
		return false
	}
	glyphSize = s
	return true
}

// reviewField is where the review screen's glyph field goes in a w×h
// screen: its left column and size.
func reviewField(w, h int) (left, cols, rows int) {
	body := h - 2 // header and footer
	switch glyphSize {
	case glyphMedium:
		left, cols = answerBox(w)
		return left, cols, min(max(body/3, 5), 12)
	case glyphSmall:
		left, cols = answerBox(w)
		return left, cols, min(max(body/4, 5), 8)
	}
	return 0, max(w, 20), max(body/2, 5)
}

// reviewTop is how many blank rows go above the review screen's column:
// none for a large glyph; else a third of the room the glyph, font line,
// answer box and message line leave, less what the item info needs, so
// opening it moves nothing unless it wouldn't fit.
func reviewTop(h, rows, info int) int {
	if glyphSize == glyphLarge {
		return 0
	}
	body := h - 2
	fixed := rows + 1 + 3 + 1
	return max(min((body-fixed)/3, body-fixed-info), 0)
}
