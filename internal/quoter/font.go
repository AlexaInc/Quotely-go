package quoter

import "strings"

// FontStackCSS returns the complete CSS font-family string.
func FontStackCSS() string {
	fonts := []string{
		"Noto Sans", "DejaVu Sans", "Liberation Sans", "FreeSans",
		"Noto Sans Math", "Noto Sans Symbols2", "Noto Sans Symbols",
		"Symbola", "Noto Music",
		"Noto Sans CJK SC", "Noto Sans CJK JP", "Noto Sans CJK KR",
		"WenQuanYi Micro Hei",
		"Noto Sans Arabic", "Amiri", "Scheherazade",
		"Noto Sans Devanagari", "Noto Sans Bengali", "Noto Sans Tamil",
		"Noto Sans Telugu", "Noto Sans Kannada", "Noto Sans Malayalam",
		"Noto Sans Gujarati", "Noto Sans Gurmukhi", "Noto Sans Oriya",
		"Noto Sans Sinhala",
		"Noto Sans Thai", "Noto Sans Lao", "Noto Sans Khmer", "Noto Sans Myanmar",
		"Noto Sans Hebrew", "Noto Sans Syriac", "Noto Sans Thaana",
		"Noto Sans Georgian", "Noto Sans Armenian", "Noto Sans Ethiopic",
		"Noto Sans Mongolian", "Noto Serif Tibetan",
		"Noto Sans Cherokee", "Noto Sans Canadian Aboriginal",
		"Noto Sans Tifinagh", "Noto Sans Vai", "Noto Sans NKo",
		"Noto Sans Adlam", "Noto Sans Bamum",
		"Noto Sans Runic", "Noto Sans Ogham", "Noto Sans Gothic",
		"Noto Sans Old Italic", "Noto Sans Old Persian",
		"Noto Sans Old Turkic", "Noto Sans Phoenician",
		"Noto Sans Ugaritic", "Noto Sans Cuneiform",
		"Noto Sans Egyptian Hieroglyphs", "Noto Sans Linear A",
		"Noto Sans Linear B", "Noto Sans Glagolitic",
		"Noto Sans Duployan", "Noto Sans SignWriting",
		"Noto Sans Deseret", "Noto Sans Shavian", "Noto Sans Osmanya",
		"Unifont Upper", "Unifont",
		"sans-serif",
	}
	quoted := make([]string, len(fonts))
	for i, f := range fonts {
		quoted[i] = "'" + f + "'"
	}
	return strings.Join(quoted, ",")
}