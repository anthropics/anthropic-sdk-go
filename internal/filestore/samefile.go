package filestore

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Fold ignores letter case, the Unicode form and the characters that HFS+ ignores, as a macOS disk can.
func Fold(name string) string {
	kept := strings.Map(func(r rune) rune {
		if unicode.Is(ignoredByHFS, r) {
			return -1
		}
		return r
	}, name)
	// Some letters, such as the Greek sigma, have two lowercase forms but one uppercase form.
	return strings.ToLower(strings.ToUpper(norm.NFKC.String(kept)))
}

var ignoredByHFS = &unicode.RangeTable{R16: []unicode.Range16{
	{Lo: 0x200C, Hi: 0x200F, Stride: 1},
	{Lo: 0x202A, Hi: 0x202E, Stride: 1},
	{Lo: 0x206A, Hi: 0x206F, Stride: 1},
	{Lo: 0xFEFF, Hi: 0xFEFF, Stride: 1},
}}
