package ansi

import xansi "github.com/charmbracelet/x/ansi"

// Method controls how display width is calculated.
type Method = xansi.Method

// Display width methods.
const (
	WcWidth       = xansi.WcWidth
	GraphemeWidth = xansi.GraphemeWidth
)

// Strip removes ANSI escape codes from a string.
func Strip(s string) string {
	return xansi.Strip(s)
}

// StringWidth returns the display width of a string in cells,
// ignoring ANSI escape codes and accounting for wide characters.
// Uses grapheme clustering.
func StringWidth(s string) int {
	return xansi.StringWidth(s)
}

// Truncate truncates a string to a given cell width, appending `tail`
// if the string was truncated. ANSI escape codes are preserved.
func Truncate(s string, length int, tail string) string {
	return xansi.Truncate(s, length, tail)
}

// StringWidthWc returns the display width of a string in cells, like
// [StringWidth], but measures each rune with wcwidth instead of grapheme
// clustering.
func StringWidthWc(s string) int {
	return xansi.StringWidthWc(s)
}

// TruncateWc truncates a string to a given cell width, like [Truncate], but
// measures each rune with wcwidth instead of grapheme clustering.
func TruncateWc(s string, length int, tail string) string {
	return xansi.TruncateWc(s, length, tail)
}

// TruncateLeft removes `n` cells from the start of a string, prepending
// `prefix` if anything was removed. ANSI escape codes are preserved.
func TruncateLeft(s string, n int, prefix string) string {
	return xansi.TruncateLeft(s, n, prefix)
}

// TruncateLeftWc removes `n` cells from the start of a string, like
// [TruncateLeft], but measures each rune with wcwidth instead of grapheme
// clustering.
func TruncateLeftWc(s string, n int, prefix string) string {
	return xansi.TruncateLeftWc(s, n, prefix)
}

// Cut returns the cells of a string between columns `left` (inclusive) and
// `right` (exclusive). ANSI escape codes are preserved.
func Cut(s string, left, right int) string {
	return xansi.Cut(s, left, right)
}

// Hardwrap wraps a string at exactly `limit` cells, breaking words where
// needed. If `preserveSpace` is false, leading spaces on each new line are
// dropped. ANSI escape codes are preserved.
func Hardwrap(s string, limit int, preserveSpace bool) string {
	return xansi.Hardwrap(s, limit, preserveSpace)
}

// FirstGraphemeCluster returns the first grapheme cluster of `b` and its
// display width in cells, measured with method `m`.
func FirstGraphemeCluster[T string | []byte](b T, m Method) (T, int) {
	return xansi.FirstGraphemeCluster(b, m)
}
