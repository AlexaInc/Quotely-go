package quoter

// TelegramColor returns the hex color for a Telegram name-color ID (0-9).
func TelegramColor(id int) string {
	m := map[int]string{
		0: "#FF516A", 1: "#FF9442", 2: "#C66FFF",
		3: "#50D892", 4: "#64D4F5", 5: "#5095ED",
		6: "#FF66A6", 7: "#FF8280", 8: "#EDD64E", 9: "#C66FFF",
	}
	if c, ok := m[id%10]; ok {
		return c
	}
	return "#00ffff"
}

// EscapeHTML escapes & < > " ' for safe HTML embedding.
func EscapeHTML(s string) string {
	b := make([]byte, 0, len(s)+32)
	for _, r := range s {
		switch r {
		case '&':
			b = append(b, '&', 'a', 'm', 'p', ';')
		case '<':
			b = append(b, '&', 'l', 't', ';')
		case '>':
			b = append(b, '&', 'g', 't', ';')
		case '"':
			b = append(b, '&', 'q', 'u', 'o', 't', ';')
		case '\'':
			b = append(b, '&', '#', '3', '9', ';')
		default:
			b = append(b, string(r)...)
		}
	}
	return string(b)
}