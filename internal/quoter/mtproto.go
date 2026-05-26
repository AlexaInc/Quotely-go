package quoter

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/disintegration/imaging"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

// ── MTProto client ─────────────────────────────────────────────────────────

var (
	mtpClient    *tg.Client
	mtpAPI       *telegram.Client
	mtpMu        sync.Mutex
	mtpConnected bool
)

// MTProtoIsAvailable checks if the required env vars are set.
func MTProtoIsAvailable() bool {
	id, _ := strconv.Atoi(os.Getenv("TG_API_ID"))
	hash := os.Getenv("TG_API_HASH")
	tok := os.Getenv("BOT_TOKEN")
	return id > 0 && hash != "" && tok != ""
}

// connectMTProto connects to Telegram via MTProto as a bot.
func connectMTProto() (*tg.Client, error) {
	mtpMu.Lock()
	defer mtpMu.Unlock()

	if mtpClient != nil && mtpConnected {
		return mtpClient, nil
	}

	apiID, _ := strconv.Atoi(os.Getenv("TG_API_ID"))
	apiHash := os.Getenv("TG_API_HASH")
	botToken := os.Getenv("BOT_TOKEN")

	if apiID == 0 || apiHash == "" || botToken == "" {
		return nil, fmt.Errorf("mtproto: TG_API_ID, TG_API_HASH, BOT_TOKEN required")
	}

	log.Println("🔌 Connecting to Telegram MTProto as bot...")

	client := telegram.NewClient(telegram.AppID(apiID), apiHash, telegram.Options{})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := client.Run(ctx, func(ctx context.Context) error {
		flow := auth.NewFlow(
			auth.Bot(botToken),
			auth.SendCodeOptions{},
		)
		return client.Auth().IfNecessary(ctx, flow)
	}); err != nil {
		return nil, fmt.Errorf("mtproto auth: %w", err)
	}

	mtpAPI = client
	mtpClient = client.API()
	mtpConnected = true

	log.Println("✅ MTProto connected as bot")
	return mtpClient, nil
}

// ── Premium emoji cache ────────────────────────────────────────────────────

var (
	emojiCache  = map[string]string{}
	emojiFailed = map[string]bool{}
	emojiMu     sync.RWMutex
)

// batchFetchPremiumEmojis fetches premium custom emoji stickers via MTProto.
func batchFetchPremiumEmojis(ids []string) {
	unique := map[string]bool{}
	var toFetch []string
	emojiMu.RLock()
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || id == "null" || id == "undefined" {
			continue
		}
		if _, ok := emojiCache[id]; ok {
			continue
		}
		if emojiFailed[id] {
			continue
		}
		if !unique[id] {
			unique[id] = true
			toFetch = append(toFetch, id)
		}
	}
	emojiMu.RUnlock()
	if len(toFetch) == 0 {
		return
	}

	log.Printf("🔍 MTProto: fetching %d premium emoji(s)...", len(toFetch))

	api, err := connectMTProto()
	if err != nil {
		log.Printf("⚠️  MTProto connect failed: %v", err)
		markAllFailed(toFetch)
		return
	}

	// Convert string IDs to int64
	var docIDs []int64
	for _, id := range toFetch {
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			continue
		}
		docIDs = append(docIDs, n)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Call messages.getCustomEmojiDocuments
	res, err := api.MessagesGetCustomEmojiDocuments(ctx, docIDs)
	if err != nil {
		log.Printf("⚠️  MTProto getCustomEmojiDocuments: %v", err)
		markAllFailed(toFetch)
		return
	}

	docs, ok := res.(tg.DocumentClassArray)
	if !ok {
		// It might be a single Document
		if single, ok := res.(*tg.Document); ok {
			docs = tg.DocumentClassArray{single}
		} else {
			log.Printf("⚠️  MTProto: unexpected response type %T", res)
			markAllFailed(toFetch)
			return
		}
	}

	log.Printf("   MTProto: got %d document(s)", len(docs))

	// Download each document
	var wg sync.WaitGroup
	type result struct {
		id  string
		buf []byte
		err error
	}
	ch := make(chan result, len(docs))

	for i, doc := range docs {
		wg.Add(1)
		go func(idx int, d tg.DocumentClass) {
			defer wg.Done()
			origID := ""
			if idx < len(toFetch) {
				origID = toFetch[idx]
			}
			if origID == "" {
				origID = fmt.Sprintf("%d", d.GetID())
			}

			buf, err := downloadEmojiDoc(ctx, api, d)
			ch <- result{id: origID, buf: buf, err: err}
		}(i, doc)
	}
	wg.Wait()
	close(ch)

	for r := range ch {
		if r.err != nil {
			log.Printf("⚠️  MTProto download %s: %v", r.id, r.err)
			emojiMu.Lock()
			emojiFailed[r.id] = true
			emojiMu.Unlock()
			continue
		}
		dataURI, err := bufferToDataURI(r.buf)
		if err != nil {
			log.Printf("⚠️  MTProto convert %s: %v", r.id, err)
			emojiMu.Lock()
			emojiFailed[r.id] = true
			emojiMu.Unlock()
			continue
		}
		emojiMu.Lock()
		emojiCache[r.id] = dataURI
		emojiMu.Unlock()
		log.Printf("✅ Premium emoji loaded: %s (%d bytes)", r.id, len(r.buf))
	}

	// Mark remaining as failed
	emojiMu.Lock()
	for _, id := range toFetch {
		if _, ok := emojiCache[id]; !ok {
			emojiFailed[id] = true
		}
	}
	emojiMu.Unlock()
}

func downloadEmojiDoc(ctx context.Context, api *tg.Client, doc tg.DocumentClass) ([]byte, error) {
	d, ok := doc.AsNotEmpty()
	if !ok {
		return nil, fmt.Errorf("DocumentEmpty")
	}

	if isAnimated(d) {
		// Try thumbnail first for animated emojis
		if thumb := bestThumb(d); thumb != nil {
			buf := downloadThumbnail(ctx, api, d, thumb)
			if buf != nil && len(buf) >= 10 {
				return buf, nil
			}
		}
	}
	// Download full document
	return downloadFullDocument(ctx, api, d)
}

func isAnimated(d *tg.Document) bool {
	return d.MimeType == "application/x-tgsticker" || d.MimeType == "video/webm"
}

func bestThumb(d *tg.Document) tg.PhotoSizeClass {
	var best tg.PhotoSizeClass
	priority := []string{"m", "s", "a", "b", "v"}
	for _, ptype := range priority {
		for _, sz := range d.Thumbs {
			if s, ok := sz.(*tg.PhotoSize); ok {
				if s.Type == ptype {
					return sz
				}
			}
			if _, ok := sz.(*tg.PhotoStrippedSize); ok {
				if best == nil {
					best = sz
				}
			}
		}
		if best != nil {
			return best
		}
	}
	return nil
}

func downloadThumbnail(ctx context.Context, api *tg.Client, doc *tg.Document, thumb tg.PhotoSizeClass) []byte {
	loc := &tg.InputDocumentFileLocation{
		ID:            doc.ID,
		AccessHash:    doc.AccessHash,
		FileReference: doc.FileReference,
		ThumbSize:     thumb.GetType(),
	}
	return downloadWithOffset(ctx, api, loc, 512*1024)
}

func downloadFullDocument(ctx context.Context, api *tg.Client, doc *tg.Document) ([]byte, error) {
	loc := &tg.InputDocumentFileLocation{
		ID:            doc.ID,
		AccessHash:    doc.AccessHash,
		FileReference: doc.FileReference,
		ThumbSize:     "",
	}
	buf := downloadWithOffset(ctx, api, loc, 2*1024*1024)
	if buf == nil || len(buf) < 10 {
		return nil, fmt.Errorf("empty document")
	}
	return buf, nil
}

func downloadWithOffset(ctx context.Context, api *tg.Client, loc tg.InputFileLocationClass, maxSize int) []byte {
	var all []byte
	offset := int64(0)
	limit := int32(256 * 1024)

	ctx2, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	for {
		req := &tg.UploadGetFileRequest{
			Location: loc,
			Offset:   offset,
			Limit:    limit,
			Precise:  false,
			CDNSupported: false,
		}
		res, err := api.UploadGetFile(ctx2, req)
		if err != nil {
			return all
		}
		f, ok := res.(*tg.UploadFile)
		if !ok {
			return all
		}
		all = append(all, f.Bytes...)
		offset += int64(len(f.Bytes))
		if len(f.Bytes) < int(limit) || len(all) >= maxSize {
			return all
		}
	}
}

func markAllFailed(ids []string) {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	for _, id := range ids {
		emojiFailed[id] = true
	}
}

func getPremiumEmojiB64(id string) string {
	id = strings.TrimSpace(id)
	if id == "" || id == "null" || id == "undefined" {
		return ""
	}
	emojiMu.RLock()
	defer emojiMu.RUnlock()
	return emojiCache[id]
}

func renderPremiumEmojiOrFallback(customEmojiID, fallbackText, provider, cssClass string) string {
	b64 := getPremiumEmojiB64(customEmojiID)
	if b64 != "" {
		if fallbackText != "" && IsEmoji(fallbackText) {
			extra := buildEmojiURLs(fallbackText, provider)
			return imgTagWithFallback(append([]string{b64}, extra...), cssClass)
		}
		return fmt.Sprintf(`<img src="%s" class="%s" onerror="this.style.display='none'" alt="">`, b64, cssClass)
	}
	if fallbackText != "" && IsEmoji(fallbackText) {
		return emojiImgTag(fallbackText, cssClass, provider)
	}
	return EscapeHTML(fallbackText)
}

// ── Buffer → data URI ──────────────────────────────────────────────────────

func bufferToDataURI(buf []byte) (string, error) {
	if len(buf) < 50 {
		return "", fmt.Errorf("too small")
	}
	img, err := imaging.Decode(bytes.NewReader(buf))
	if err != nil {
		return "", err
	}
	resized := imaging.Fit(img, 128, 128, imaging.Lanczos)
	var out bytes.Buffer
	if err := pngEncode(&out, resized); err != nil {
		return "", err
	}
	return "data:image/png;base64," + b64Encode(out.Bytes()), nil
}
