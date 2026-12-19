package ansi_test

import (
	"testing"

	"github.com/gechr/x/ansi"
	"github.com/stretchr/testify/assert"
)

// family is one grapheme cluster built from 3 emoji joined by ZWJ. Grapheme
// clustering measures it as 2 cells, wcwidth as 6 (2 per emoji).
const family = "👩‍👩‍👧"

func TestStringWidthWc(t *testing.T) {
	assert.Equal(t, 2, ansi.StringWidth(family))
	assert.Equal(t, 6, ansi.StringWidthWc(family))
	assert.Equal(t, 3, ansi.StringWidthWc("\x1b[31mred\x1b[m"))
}

func TestTruncateWc(t *testing.T) {
	assert.Equal(t, "こん…", ansi.TruncateWc("こんに", 5, "…"))
	assert.Equal(t, "\x1b[1mab\x1b[m", ansi.TruncateWc("\x1b[1mabc\x1b[m", 2, ""))
}

func TestTruncateLeft(t *testing.T) {
	assert.Equal(t, "…World!", ansi.TruncateLeft("Hello, World!", 7, "…"))
	assert.Equal(t, "\x1b[1mb\x1b[m", ansi.TruncateLeft("\x1b[1mab\x1b[m", 1, ""))
}

func TestTruncateLeftWc(t *testing.T) {
	assert.Equal(t, "…んに", ansi.TruncateLeftWc("こんに", 2, "…"))
	assert.Equal(t, "\x1b[1mbc\x1b[m", ansi.TruncateLeftWc("\x1b[1mabc\x1b[m", 1, ""))
}

func TestCut(t *testing.T) {
	assert.Equal(t, "World", ansi.Cut("Hello, World!", 7, 12))
	assert.Equal(t, "\x1b[1mb\x1b[m", ansi.Cut("\x1b[1mabc\x1b[m", 1, 2))
	assert.Equal(t, "a", ansi.Cut(family+"ab", 2, 3))
}

func TestHardwrap(t *testing.T) {
	assert.Equal(t, "abc\ndef\ngh", ansi.Hardwrap("abcdefgh", 3, false))
	assert.Equal(t, "ab\ncd", ansi.Hardwrap("ab cd", 2, false))
	assert.Equal(t, "ab\n c\nd", ansi.Hardwrap("ab cd", 2, true))
}

func TestFirstGraphemeCluster(t *testing.T) {
	cluster, width := ansi.FirstGraphemeCluster(family+"ab", ansi.GraphemeWidth)
	assert.Equal(t, family, cluster)
	assert.Equal(t, 2, width)

	bytes, width := ansi.FirstGraphemeCluster([]byte("éx"), ansi.WcWidth)
	assert.Equal(t, []byte("é"), bytes)
	assert.Equal(t, 1, width)
}
