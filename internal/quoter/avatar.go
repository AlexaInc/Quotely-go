package quoter

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/disintegration/imaging"
)

// avatarB64 returns a data URI for the avatar.
func avatarB64(inputB64, firstName, lastName, color string) string {
	if inputB64 != "" {
		buf, err := b64Decode(inputB64)
		if err == nil && len(buf) > 50 {
			img, err := imaging.Decode(bytes.NewReader(buf))
			if err == nil {
				resized := imaging.Fit(img, 128, 128, imaging.Lanczos)
				var out bytes.Buffer
				if pngEncode(&out, resized) == nil {
					return "data:image/png;base64," + b64Encode(out.Bytes())
				}
			}
		}
	}
	return dummyAvatarB64(firstName, lastName, color)
}

func dummyAvatarB64(first, last, color string) string {
	a := ""
	if first != "" {
		a += string([]rune(first)[0])
	}
	if last != "" {
		a += string([]rune(last)[0])
	}
	initials := strings.ToUpper(a)
	if initials == "" {
		initials = "?"
	}
	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100"><rect width="100" height="100" fill="%s" rx="50"/><text x="50" y="50" text-anchor="middle" dy=".35em" font-family="sans-serif" font-size="40" font-weight="500" fill="#fff">%s</text></svg>`,
		color, EscapeHTML(initials))
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}