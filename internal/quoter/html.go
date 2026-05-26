package quoter

import (
	"fmt"
	"strings"
)

const Scale = 4.5
const msgBG = "#111112"

var (
	ppSize = int(38 * Scale)
	nameFS = int(16 * Scale)
	msgFS  = int(16 * Scale)
)

func buildHTML(messages []Message) (string, error) {
	rows := buildRows(messages)
	return assembleHTML(rows)
}

func buildRows(msgs []Message) []row {
	rows := make([]row, len(msgs))
	for i, m := range msgs {
		prov := m.EmojiProvider
		if prov == "" {
			prov = "apple"
		}
		name := strings.TrimSpace(m.FirstName + " " + m.LastName)
		if name == "" {
			name = "User"
		}
		color := TelegramColor(m.NameColorID)
		av := avatarB64(m.AvatarBase64, m.FirstName, m.LastName, color)

		var mediaDataURI string
		if m.MediaBase64 != "" {
			buf, _ := b64Decode(m.MediaBase64)
			if len(buf) > 50 {
				mediaDataURI = "data:image/png;base64," + b64Encode(resizeMedia(buf))
			}
		}
		isSticker := m.IsSticker || strings.EqualFold(m.MediaType, "sticker")
		isPhotoOnly := !isSticker && m.MediaBase64 != "" && strings.TrimSpace(m.Message) == ""

		rColor := TelegramColor(m.ReplySenderColor)
		rNameHTML := ""
		if m.ReplySender != "" {
			rNameHTML = nameToHTML(m.ReplySender, rColor, int(float64(nameFS)*0.85), prov)
		}
		rMsgHTML := ""
		if m.ReplyMessage != "" {
			if len(m.ReplyEntities) > 0 {
				rMsgHTML = msgToHTML(m.ReplyMessage, m.ReplyEntities, prov)
			} else {
				rMsgHTML = msgToHTML(m.ReplyMessage, nil, prov)
			}
		}
		fwdHTML := ""
		if m.ForwardName != "" {
			fwdHTML = nameToHTML(m.ForwardName, "#64b5f6", int(float64(nameFS)*0.75), prov)
		}
		statusHTML := ""
		if m.CustomEmojiID != "" && m.CustomEmojiID != "null" {
			statusHTML = renderPremiumEmojiOrFallback(m.CustomEmojiID, "⭐", prov, "premium-emoji")
		}
		msgHTML := msgToHTML(m.Message, m.Entities, prov)

		rows[i] = row{
			msg: m, name: name, color: color,
			nameHTML:   nameToHTML(name, color, nameFS, prov),
			avatarB64:  av,
			mediaB64:   mediaDataURI,
			rColor:     rColor,
			rNameHTML:  rNameHTML,
			rMsgHTML:   rMsgHTML,
			statusHTML: statusHTML,
			msgHTML:    msgHTML,
			isSticker:  isSticker,
			isPhotoOnly: isPhotoOnly,
			fwdHTML:    fwdHTML,
		}
	}
	// Compute grouping
	for i := range rows {
		r := &rows[i]
		var prev, next *row
		if i > 0 {
			prev = &rows[i-1]
		}
		if i < len(rows)-1 {
			next = &rows[i+1]
		}
		samePrev := prev != nil && prev.msg.ID == r.msg.ID && prev.msg.ForwardName == ""
		sameNext := next != nil && next.msg.ID == r.msg.ID && next.msg.ForwardName == ""

		switch {
		case !samePrev && !sameNext:
			r.groupClass = "single-message"
		case samePrev && sameNext:
			r.groupClass = "middle-in-group"
		case samePrev:
			r.groupClass = "last-in-group"
		case sameNext:
			r.groupClass = "first-in-group"
		}
		if !samePrev && i > 0 {
			r.breakClass = "sender-break"
		}
		r.showName = !samePrev && !r.isSticker && !r.isPhotoOnly
		r.showAvatar = !sameNext
	}
	return rows
}

func assembleHTML(rows []row) (string, error) {
	var body strings.Builder
	for _, r := range rows {
		body.WriteString(buildBubble(r))
	}
	rV := int(15 * Scale)
	rsV := int(6 * Scale)
	return fmt.Sprintf(`<!DOCTYPE html><html><head><meta charset="utf-8"><style>%s</style></head><body><div id="wrap">%s</div></body></html>`,
		buildCSS(rV, rsV), body.String()), nil
}

func buildBubble(r row) string {
	cls := []string{"bubble-container", "in", r.groupClass}
	if r.isSticker {
		cls = append(cls, "is-sticker")
	}
	if r.isPhotoOnly {
		cls = append(cls, "is-photo-only")
	}
	if r.breakClass != "" {
		cls = append(cls, r.breakClass)
	}
	ppCls := "bubble-pp"
	if !r.showAvatar {
		ppCls += " hidden"
	}
	var ppDiv string
	if r.showAvatar {
		ppDiv = fmt.Sprintf(`<div class="%s" style="background-image:url(%s)"></div>`, ppCls, r.avatarB64)
	} else {
		ppDiv = fmt.Sprintf(`<div class="%s"></div>`, ppCls)
	}

	// Photo-only: floating image
	if r.isPhotoOnly {
		return fmt.Sprintf(`<div class="%s">%s<img src="%s" class="photo-only-img" alt=""></div>`,
			strings.Join(cls, " "), ppDiv, r.mediaB64)
	}
	// Sticker
	if r.isSticker && r.mediaB64 != "" {
		return fmt.Sprintf(`<div class="%s">%s<img src="%s" class="standalone-sticker" alt=""></div>`,
			strings.Join(cls, " "), ppDiv, r.mediaB64)
	}
	if r.isSticker {
		return fmt.Sprintf(`<div class="%s">%s<div class="bubble"><div class="bubble-content">[Sticker]</div></div></div>`,
			strings.Join(cls, " "), ppDiv)
	}

	var inner strings.Builder
	if r.fwdHTML != "" {
		inner.WriteString(fmt.Sprintf(`<div class="f-line">Forwarded from %s</div>`, r.fwdHTML))
	}
	if r.showName {
		inner.WriteString(fmt.Sprintf(`<div class="bubble-name">%s%s</div>`, r.nameHTML, r.statusHTML))
	}
	if r.rNameHTML != "" {
		inner.WriteString(fmt.Sprintf(
			`<div class="reply-block" style="border-left-color:%s"><span class="reply-name" style="color:%s">%s</span><span class="reply-text">%s</span></div>`,
			r.rColor, r.rColor, r.rNameHTML, r.rMsgHTML))
	}
	if r.mediaB64 != "" {
		isTop := r.fwdHTML == "" && !r.showName && r.rNameHTML == ""
		mCls := "media-wrapper"
		if isTop {
			mCls += " is-top"
		}
		inner.WriteString(fmt.Sprintf(`<div class="%s"><img src="%s" class="sticker-img" alt=""></div>`, mCls, r.mediaB64))
	}
	if r.msgHTML != "" {
		inner.WriteString(fmt.Sprintf(`<div class="msg-text">%s</div>`, r.msgHTML))
	}

	bCls := []string{"bubble"}
	if r.mediaB64 != "" && !r.isSticker {
		bCls = append(bCls, "has-media")
	}
	return fmt.Sprintf(`<div class="%s">%s<div class="%s"><div class="bubble-content">%s</div></div></div>`,
		strings.Join(cls, " "), ppDiv, strings.Join(bCls, " "), inner.String())
}

func buildCSS(r, rs int) string {
	padV := int(5 * Scale)
	padH := int(8 * Scale)
	padB := int(6 * Scale)
	avGap := int(5 * Scale)

	return fmt.Sprintf(`
:root {--r:%dpx;--rs:%dpx;--pad-v:%dpx;--pad-h:%dpx;--pad-b:%dpx;--av-size:%dpx;--av-gap:%dpx;}
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:%s;background:transparent;-webkit-font-smoothing:antialiased;-moz-osx-font-smoothing:grayscale;text-rendering:optimizeLegibility;font-variant-ligatures:normal;font-feature-settings:"kern","liga","clig","calt"}
#wrap{display:inline-flex;flex-direction:column;gap:0;padding:%dpx;background:transparent}
.bubble-container{display:flex;align-items:flex-end;position:relative;width:max-content;min-width:%dpx;max-width:%dpx;margin:%dpx %dpx;gap:var(--av-gap)}
.bubble-container.sender-break{margin-top:%dpx}
.bubble-pp{width:var(--av-size);height:var(--av-size);border-radius:50%%;flex-shrink:0;background-size:cover;background-position:center;overflow:hidden;box-shadow:0 0 0 2px rgba(255,255,255,0.05)}
.bubble-pp.hidden{opacity:0;pointer-events:none}
.bubble{position:relative;padding:var(--pad-v) var(--pad-h) var(--pad-b);background:%s;color:#fff;font-size:%dpx;line-height:1.3125;width:fit-content;max-width:100%%;overflow-wrap:anywhere;border-radius:var(--r);display:flex;flex-direction:column}
.bubble-container.in.single-message .bubble{border-radius:var(--r) var(--r) var(--r) 0}
.bubble-container.in.first-in-group .bubble{border-radius:var(--r) var(--r) var(--r) var(--rs)}
.bubble-container.in.middle-in-group .bubble{border-radius:var(--rs) var(--r) var(--r) var(--rs)}
.bubble-container.in.last-in-group .bubble{border-radius:var(--rs) var(--r) var(--r) 0}
.bubble::before{content:"";display:none;position:absolute}
.bubble-container.in.last-in-group .bubble::before,.bubble-container.in.single-message .bubble::before{display:block;bottom:0;left:-%dpx;width:0;height:0;border-style:solid;border-width:0 0 %dpx %dpx;border-color:transparent transparent %s transparent}
.bubble-container.is-sticker .bubble::before,.bubble-container.is-photo-only .bubble::before{display:none !important}
.media-wrapper{margin:0 calc(-1*var(--pad-h)) %dpx calc(-1*var(--pad-h));overflow:hidden;line-height:0}
.media-wrapper.is-top{margin-top:calc(-1*var(--pad-v))}
.bubble-container.in.single-message .media-wrapper.is-top{border-radius:var(--r) var(--r) 0 0}
.bubble-container.in.first-in-group .media-wrapper.is-top{border-radius:var(--r) var(--r) 0 0}
.bubble-container.in.middle-in-group .media-wrapper.is-top{border-radius:var(--rs) var(--r) 0 0}
.bubble-container.in.last-in-group .media-wrapper.is-top{border-radius:var(--rs) var(--r) 0 0}
.sticker-img{width:100%%;height:auto;display:block;max-height:%dpx;object-fit:cover}
.bubble-container.is-photo-only{align-items:flex-end;gap:var(--av-gap)}
.bubble-container.is-photo-only .bubble,.bubble-container.is-photo-only .bubble::before{display:none !important}
.photo-only-img{width:100%%;height:auto;border-radius:%dpx;display:block;max-width:%dpx}
.bubble-container.is-sticker{max-width:%dpx;align-items:flex-end;gap:var(--av-gap)}
.bubble-container.is-sticker .bubble,.bubble-container.is-sticker .bubble::before{display:none !important}
.standalone-sticker{width:%dpx;height:auto;border-radius:%dpx;display:block}
.bubble-name{font-size:%dpx;font-weight:600;margin-bottom:%dpx;display:flex;align-items:center;white-space:nowrap}
.f-line{font-size:%dpx;color:#64b5f6;margin-bottom:%dpx;opacity:0.9}
.premium-emoji{width:%dpx;height:%dpx;margin-left:%dpx;vertical-align:middle;display:inline-block}
.link{color:#64b5f6;display:inline-block;word-break:break-all;text-decoration:none}
.reply-block{background:rgba(255,255,255,0.06);border-radius:%dpx;padding:%dpx %dpx;border-left:%dpx solid;margin-bottom:%dpx;max-width:%dpx;overflow:hidden}
.reply-name{font-size:%dpx;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.reply-text{font-size:%dpx;color:#7f91a4;display:block;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.emoji{height:1.2em;width:1.2em;vertical-align:text-bottom;display:inline-block}
.msg-emoji{height:1.25em;width:1.25em;vertical-align:-0.15em;display:inline-block}
code{font-family:'JetBrains Mono','Fira Code','Inconsolata',monospace;background:rgba(255,255,255,0.1);padding:0.1em 0.3em;border-radius:4px;font-size:0.9em}
pre{font-family:'JetBrains Mono','Fira Code','Inconsolata',monospace;background:rgba(255,255,255,0.08);padding:8px;border-radius:6px;margin:4px 0;display:block;white-space:pre-wrap;word-break:break-all;font-size:0.85em;border-left:3px solid rgba(255,255,255,0.2)}
.spoiler{background:rgba(255,255,255,0.15);color:transparent;border-radius:4px;filter:blur(5px)}
.blockquote{display:block;border-left:3px solid #64b5f6;padding-left:10px;margin:4px 0;font-style:italic;color:#7f91a4}
.msg-text{line-height:1.3125}
`,
		r, rs, padV, padH, padB, ppSize, avGap,
		FontStackCSS(),
		int(30*Scale),
		int(50*Scale), int(300*Scale), int(1*Scale), int(10*Scale),
		int(10*Scale),
		msgBG, msgFS,
		int(8*Scale), int(10*Scale), int(8*Scale), msgBG,
		int(4*Scale),
		int(300*Scale),
		int(12*Scale), int(280*Scale),
		int(256*Scale),
		int(160*Scale), int(12*Scale),
		int(float64(msgFS)*0.85), int(2*Scale),
		int(float64(msgFS)*0.75), int(2*Scale),
		int(18*Scale), int(18*Scale), int(2*Scale),
		int(6*Scale), int(4*Scale), int(8*Scale), int(3*Scale), int(6*Scale),
		int(220*Scale),
		int(float64(msgFS)*0.72),
		int(float64(msgFS)*0.7),
	)
}