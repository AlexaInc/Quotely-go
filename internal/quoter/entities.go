package quoter

import (
	"fmt"
	"sort"
	"strings"
)

type tagEvent struct {
	pos    int
	kind   string // "open" | "close"
	entity MessageEntity
}

// msgToHTML converts text with Telegram entities into styled HTML.
func msgToHTML(text string, entities []MessageEntity, provider string) string {
	if text == "" {
		return ""
	}
	sorted := make([]MessageEntity, len(entities))
	copy(sorted, entities)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Offset != sorted[j].Offset {
			return sorted[i].Offset < sorted[j].Offset
		}
		return sorted[i].Length > sorted[j].Length
	})

	var tags []tagEvent
	for _, e := range sorted {
		tags = append(tags, tagEvent{pos: e.Offset, kind: "open", entity: e})
		tags = append(tags, tagEvent{pos: e.Offset + e.Length, kind: "close", entity: e})
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].pos != tags[j].pos {
			return tags[i].pos < tags[j].pos
		}
		return tags[i].kind == "close"
	})

	runes := []rune(text)
	var b strings.Builder
	cursor := 0

	writeSegs := func(s string) {
		for _, seg := range segmentText(s) {
			if IsEmoji(seg) {
				b.WriteString(emojiImgTag(seg, "emoji", provider))
			} else {
				b.WriteString(EscapeHTML(seg))
			}
		}
	}

	for i := 0; i < len(tags); i++ {
		t := tags[i]
		if t.pos > cursor {
			if t.pos <= len(runes) {
				writeSegs(string(runes[cursor:t.pos]))
			} else if cursor < len(runes) {
				writeSegs(string(runes[cursor:]))
			}
			cursor = t.pos
		}
		if t.kind == "open" {
			e := t.entity
			if isURLEntity(e.Type) {
				plain := stripTags(b.String())
				if len(plain) > 0 && !strings.HasSuffix(b.String(), "<br>") {
					b.WriteString("<br>")
				}
			}
			switch e.Type {
			case "bold":
				b.WriteString("<b>")
			case "italic":
				b.WriteString("<i>")
			case "underline":
				b.WriteString("<u>")
			case "strikethrough":
				b.WriteString("<s>")
			case "code":
				b.WriteString("<code>")
			case "pre":
				b.WriteString("<pre>")
			case "spoiler":
				b.WriteString(`<span class="spoiler">`)
			case "blockquote", "expandable_blockquote":
				b.WriteString(`<span class="blockquote">`)
			case "url", "text_url", "mention", "bot_command":
				b.WriteString(`<span class="link">`)
			case "custom_emoji":
				fallback := ""
				if e.Offset+e.Length <= len(runes) {
					fallback = string(runes[e.Offset : e.Offset+e.Length])
				}
				b.WriteString(renderPremiumEmojiOrFallback(e.CustomEmojiID, fallback, provider, "msg-emoji"))
				cursor = e.Offset + e.Length
				for i+1 < len(tags) && tags[i+1].kind == "close" &&
					tags[i+1].entity.Offset == e.Offset && tags[i+1].entity.Length == e.Length {
					i++
				}
			}
		} else { // close
			e := t.entity
			switch e.Type {
			case "bold":
				b.WriteString("</b>")
			case "italic":
				b.WriteString("</i>")
			case "underline":
				b.WriteString("</u>")
			case "strikethrough":
				b.WriteString("</s>")
			case "code":
				b.WriteString("</code>")
			case "pre":
				b.WriteString("</pre>")
			case "spoiler", "blockquote", "expandable_blockquote":
				b.WriteString("</span>")
			case "url", "text_url", "mention", "bot_command":
				b.WriteString("</span>")
			}
		}
	}
	if cursor < len(runes) {
		writeSegs(string(runes[cursor:]))
	}
	return strings.ReplaceAll(b.String(), "\n", "<br>")
}

func isURLEntity(t string) bool {
	switch t {
	case "url", "text_url", "mention", "bot_command":
		return true
	}
	return false
}

func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch r {
		case '<':
			in = true
		case '>':
			in = false
		default:
			if !in {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// nameToHTML renders a display name, turning emojis into img tags.
func nameToHTML(text, color string, fsPx int, provider string) string {
	if text == "" {
		return ""
	}
	span := fmt.Sprintf(`style="color:%s;font-size:%dpx"`, color, fsPx)
	var b strings.Builder
	for _, seg := range segmentText(text) {
		if IsEmoji(seg) {
			b.WriteString(emojiImgTag(seg, "emoji", provider))
		} else {
			b.WriteString(fmt.Sprintf(`<span %s>%s</span>`, span, EscapeHTML(seg)))
		}
	}
	return b.String()
}