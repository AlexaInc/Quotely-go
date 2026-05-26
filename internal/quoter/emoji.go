package quoter

import (
	"fmt"
	"strings"
)

// ── Emoji detection ────────────────────────────────────────────────────────

// IsEmoji returns true if every rune in s is emoji-related.
func IsEmoji(s string) bool {
	rs := []rune(s)
	if len(rs) == 0 {
		return false
	}
	for _, r := range rs {
		if !isEmojiRune(r) {
			return false
		}
	}
	return true
}

func isEmojiRune(r rune) bool {
	switch {
	case r == 0xFE0F, r == 0x200D, r == 0x20E3,
		r >= 0x1F1E6 && r <= 0x1F1FF,
		r >= 0x1F3FB && r <= 0x1F3FF:
		return true
	case r >= 0x1F600 && r <= 0x1F64F,
		r >= 0x1F300 && r <= 0x1F5FF,
		r >= 0x1F680 && r <= 0x1F6FF,
		r >= 0x1F900 && r <= 0x1F9FF,
		r >= 0x1FA00 && r <= 0x1FAFF,
		r >= 0x2600 && r <= 0x27BF,
		r >= 0x2300 && r <= 0x23FF,
		r >= 0x2B50 && r <= 0x2B55,
		r >= 0x3030 && r <= 0x303D,
		r >= 0x3297 && r <= 0x3299,
		r == 0x00A9 || r == 0x00AE || r == 0x2122 || r == 0x2139,
		r >= 0x2328 && r <= 0x23CF,
		r >= 0x24C2 && r <= 0x1F251:
		return true
	}
	return false
}

// segmentText splits text into grapheme-like chunks, joining ZWJ sequences.
func segmentText(s string) []string {
	rs := []rune(s)
	var out []string
	i := 0
	for i < len(rs) {
		start := i
		for i+1 < len(rs) && (rs[i] == 0x200D || rs[i+1] == 0x200D || rs[i+1] == 0xFE0F || rs[i+1] == 0x20E3) {
			i++
			if rs[i-1] == 0x200D && i < len(rs) {
				i++
			}
		}
		i++
		out = append(out, string(rs[start:i]))
	}
	return out
}

// ── Emoji CDN providers ────────────────────────────────────────────────────

type emojiProviderFn func(codepoints []string) []string

var providers = map[string]emojiProviderFn{
	"apple": func(cps []string) []string {
		return variantURLs(cps, "apple")
	},
	"google": func(cps []string) []string {
		return variantURLs(cps, "google")
	},
	"twitter": func(cps []string) []string {
		return twemojiURLs(cps)
	},
	"facebook": func(cps []string) []string {
		return variantURLs(cps, "facebook")
	},
	"microsoft": func(cps []string) []string {
		return variantURLs(cps, "microsoft")
	},
	"samsung": func(cps []string) []string {
		return variantURLs(cps, "samsung")
	},
	"whatsapp": func(cps []string) []string {
		return variantURLs(cps, "whatsapp")
	},
	"openmoji": func(cps []string) []string {
		return openmojiURLs(cps)
	},
	"emojione": func(cps []string) []string {
		return variantURLs(cps, "joypixels")
	},
}

func variantURLs(cps []string, provider string) []string {
	var urls []string
	for _, cp := range codepointVariants(cps) {
		urls = append(urls,
			fmt.Sprintf("https://cdn.jsdelivr.net/npm/emoji-datasource-%s/img/%s/64/%s.png", provider, provider, cp))
	}
	return urls
}
func twemojiURLs(cps []string) []string {
	var urls []string
	for _, cp := range codepointVariants(cps) {
		urls = append(urls,
			fmt.Sprintf("https://cdn.jsdelivr.net/gh/twitter/twemoji@latest/assets/72x72/%s.png", cp))
	}
	return urls
}
func openmojiURLs(cps []string) []string {
	var urls []string
	for _, cp := range codepointVariants(cps) {
		urls = append(urls,
			fmt.Sprintf("https://cdn.jsdelivr.net/npm/openmoji@latest/color/72x72/%s.png", strings.ToUpper(cp)))
	}
	return urls
}

func toCodepoints(emoji string) []string {
	var cps []string
	for _, r := range emoji {
		cps = append(cps, fmt.Sprintf("%x", r))
	}
	return cps
}

func codepointVariants(cps []string) []string {
	joined := strings.Join(cps, "-")
	noFe0f := drop(cps, "fe0f")
	noFe0fS := strings.Join(noFe0f, "-")
	noZWJ := noFe0fS
	if strings.Contains(joined, "200d") {
		noZWJ = joined
	}
	base := cps[0]
	noFe0fNoVarS := strings.Join(drop(cps, "fe0f", "200d"), "-")

	seen := map[string]bool{}
	var res []string
	for _, s := range []string{noZWJ, joined, noFe0fS, noFe0fNoVarS, base} {
		if s != "" && !seen[s] {
			seen[s] = true
			res = append(res, s)
		}
	}
	return res
}

func drop(slice []string, vals ...string) []string {
	out := make([]string, 0, len(slice))
outer:
	for _, s := range slice {
		for _, v := range vals {
			if s == v {
				continue outer
			}
		}
		out = append(out, s)
	}
	return out
}

func buildEmojiURLs(emoji, provider string) []string {
	cps := toCodepoints(emoji)
	if len(cps) == 0 {
		return nil
	}
	builder, ok := providers[provider]
	if !ok {
		builder = providers["apple"]
	}
	var urls []string
	urls = append(urls, builder(cps)...)
	for _, fb := range []string{"apple", "google", "twitter", "facebook"} {
		if fb == provider {
			continue
		}
		urls = append(urls, providers[fb](cps)...)
	}
	return urls
}

func emojiImgTag(emoji, class, provider string) string {
	urls := buildEmojiURLs(emoji, provider)
	if len(urls) == 0 {
		return EscapeHTML(emoji)
	}
	return imgTagWithFallback(urls, class)
}

func imgTagWithFallback(urls []string, class string) string {
	if len(urls) == 0 {
		return ""
	}
	onerror := "this.style.display='none';this.onerror=null;"
	for i := len(urls) - 1; i >= 1; i-- {
		onerror = fmt.Sprintf("this.onerror=function(){%s};this.src='%s';", onerror, urls[i])
	}
	return fmt.Sprintf(`<img src="%s" class="%s" onerror="%s" alt="">`, urls[0], class, onerror)
}