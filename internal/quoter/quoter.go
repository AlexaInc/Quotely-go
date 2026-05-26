package quoter

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/disintegration/imaging"
	webpenc "github.com/kolesa-team/go-webp/encoder"
	goWebp "github.com/kolesa-team/go-webp/webp"
)

// ── Browser pool ───────────────────────────────────────────────────────────

var (
	browserCtx    context.Context
	browserCancel context.CancelFunc
	browserLock   sync.Mutex
	pagePool      = make(chan context.Context, 3)
	poolOnce      sync.Once
)

func initBrowser() {
	browserLock.Lock()
	defer browserLock.Unlock()
	if browserCtx != nil {
		return
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.DisableGPU,
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-zygote", true),
		chromedp.Flag("single-process", true),
		chromedp.Flag("hide-scrollbars", true),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("disable-translate", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("font-render-hinting", "none"),
		chromedp.Flag("enable-font-antialiasing", true),
		chromedp.WindowSize(5000, 5000),
	)
	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	browserCtx, browserCancel = chromedp.NewContext(allocCtx)
	if err := chromedp.Run(browserCtx); err != nil {
		log.Printf("⚠️  Browser pre-warm: %v", err)
	} else {
		log.Println("✅ Chromium ready (chromedp)")
	}
}

func acquirePage() (context.Context, func(), error) {
	poolOnce.Do(initBrowser)
	select {
	case ctx := <-pagePool:
		if err := chromedp.Run(ctx, chromedp.Evaluate("true", nil)); err == nil {
			return ctx, func() { releasePage(ctx) }, nil
		}
	default:
	}
	ctx, _ := chromedp.NewContext(browserCtx)
	return ctx, func() { releasePage(ctx) }, nil
}

func releasePage(ctx context.Context) {
	select {
	case pagePool <- ctx:
	default:
	}
}

// ── Public API ─────────────────────────────────────────────────────────────

// CreateImage renders a quote sticker from messages and returns WebP or PNG.
func CreateImage(messages []Message, useWebP bool) ([]byte, error) {
	// Pre-fetch all premium emojis in one batch via MTProto
	allIDs := collectEmojiIDs(messages)
	if len(allIDs) > 0 && MTProtoIsAvailable() {
		batchFetchPremiumEmojis(allIDs)
	}

	htmlStr, err := buildHTML(messages)
	if err != nil {
		return nil, fmt.Errorf("html: %w", err)
	}

	start := time.Now()
	log.Println("🎨 Rendering via chromedp...")

	ctx, release, err := acquirePage()
	if err != nil {
		return nil, fmt.Errorf("page: %w", err)
	}
	defer release()

	var bodyW, bodyH float64
	err = chromedp.Run(ctx,
		chromedp.Navigate("about:blank"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			return page.SetDocumentContent(htmlStr).Do(ctx)
		}),
		chromedp.WaitVisible("#wrap", chromedp.ByID),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.ActionFunc(func(ctx context.Context) error {
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				var done bool
				if err := chromedp.Evaluate(`(()=>{
					const imgs=[...document.querySelectorAll('img')];
					return imgs.length===0 || imgs.every(i=>i.complete);
				})()`, &done).Do(ctx); err != nil {
					return err
				}
				if done {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			return nil
		}),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var clip struct{ X, Y, W, H float64 }
			if err := chromedp.Evaluate(`(()=>{
				const el=document.querySelector('#wrap');
				if(!el) return {x:0,y:0,w:0,h:0};
				const r=el.getBoundingClientRect();
				return {x:r.x,y:r.y,w:r.width,h:r.height};
			})()`, &clip).Do(ctx); err != nil {
				return err
			}
			bodyW = clip.W
			bodyH = clip.H
			return nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	if bodyW <= 0 || bodyH <= 0 {
		return nil, fmt.Errorf("#wrap not found")
	}

	extSz := int(8 * Scale)
	var screenshot []byte
	err = chromedp.Run(ctx,
		chromedp.EmulateViewport(int64(bodyW)+int64(2*extSz), int64(bodyH)+int64(2*extSz)),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var e error
			screenshot, e = page.CaptureScreenshot().
				WithFormat(page.CaptureScreenshotFormatPng).WithFromSurface(true).Do(ctx)
			return e
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}

	log.Printf("✅ Render done in %v (%d bytes)", time.Since(start), len(screenshot))

	out, err := processScreenshot(screenshot, useWebP)
	if err != nil {
		return nil, fmt.Errorf("process: %w", err)
	}
	return out, nil
}

func processScreenshot(pngBuf []byte, useWebP bool) ([]byte, error) {
	img, err := imaging.Decode(bytes.NewReader(pngBuf))
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	trimmed := imaging.Trim(img, 5)
	extSz := int(8 * Scale)
	result := imaging.New(
		trimmed.Bounds().Dx()+2*extSz,
		trimmed.Bounds().Dy()+2*extSz,
		colorNRGBA(0, 0, 0, 0),
	)
	result = imaging.Paste(result, trimmed, image.Pt(extSz, extSz))
	result = imaging.Sharpen(result, 0.5)
	if useWebP {
		return encodeWebP(result)
	}
	return encodePNG(result)
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeWebP(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	opts, _ := webpenc.NewLosslessEncoderOptions(webpenc.PresetDefault, 100)
	if err := goWebp.Encode(&buf, img, opts); err != nil {
		return nil, fmt.Errorf("webp: %w", err)
	}
	return buf.Bytes(), nil
}

func pngEncode(w *bytes.Buffer, img image.Image) error { return png.Encode(w, img) }

func collectEmojiIDs(msgs []Message) []string {
	seen := map[string]bool{}
	var ids []string
	for _, m := range msgs {
		add := func(id string) {
			id = strings.TrimSpace(id)
			if id != "" && id != "null" && id != "undefined" && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		add(m.CustomEmojiID)
		for _, e := range m.Entities {
			add(e.CustomEmojiID)
		}
		for _, e := range m.ReplyEntities {
			add(e.CustomEmojiID)
		}
	}
	return ids
}

func colorNRGBA(r, g, b, a uint8) *image.NRGBA { return &image.NRGBA{R: r, G: g, B: b, A: a} }

func b64Decode(s string) ([]byte, error) {
	if s == "" {
		return nil, nil
	}
	if idx := strings.Index(s, ","); idx >= 0 {
		s = s[idx+1:]
	}
	return base64.StdEncoding.DecodeString(s)
}

func b64Encode(buf []byte) string { return base64.StdEncoding.EncodeToString(buf) }

func resizeMedia(buf []byte) []byte {
	img, err := imaging.Decode(bytes.NewReader(buf))
	if err != nil {
		return buf
	}
	resized := imaging.Fit(img, 1024, 1024, imaging.Lanczos)
	var out bytes.Buffer
	if err := png.Encode(&out, resized); err != nil {
		return buf
	}
	return out.Bytes()
}