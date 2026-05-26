package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/AlexaInc/quotlyliteapi-go/internal/quoter"
)

type Handler struct{ updatePassword string }

func New() *Handler {
	pwd := os.Getenv("UPDATE_PASSWORD")
	if pwd == "" {
		log.Println("⚠️  UPDATE_PASSWORD not set — /api/update endpoint DISABLED")
	} else {
		log.Println("🔐 Update endpoint password protection: ENABLED")
	}
	return &Handler{updatePassword: pwd}
}

func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, errMap("POST required"))
		return
	}
	var req quoter.GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("⚠️  Malformed JSON from %s: %v", r.RemoteAddr, err)
		writeJSON(w, 400, map[string]string{"error": "Invalid JSON", "detail": err.Error()})
		return
	}

	useWebP := true
	if req.WebP != nil {
		useWebP = *req.WebP
	}
	provider := req.EmojiProvider
	if provider == "" {
		provider = "apple"
	}
	isSticker := func(m quoter.MessageInput) bool {
		return m.IsSticker || strings.EqualFold(m.MediaType, "sticker")
	}

	var msgs []quoter.Message
	if len(req.Messages) > 0 {
		for i, m := range req.Messages {
			p := m.EmojiProvider
			if p == "" {
				p = provider
			}
			msgs = append(msgs, quoter.Message{
				ID: fmt.Sprintf("%d", i+1), FirstName: m.FirstName, LastName: m.LastName,
				Message: m.Message, NameColorID: m.NameColorID, EmojiProvider: p,
				AvatarBase64: m.AvatarBase64, MediaBase64: m.MediaBase64, MediaType: m.MediaType,
				ReplySender: m.ReplySender, ReplyMessage: m.ReplyMessage,
				ReplySenderColor: m.ReplySenderColor, ReplyEntities: m.ReplyEntities,
				CustomEmojiID: m.CustomEmojiID, Entities: m.Entities,
				IsSticker: isSticker(m), ForwardName: m.ForwardName,
				IsAbsoluteLast: i == len(req.Messages)-1,
			})
		}
	} else {
		msgs = []quoter.Message{{
			ID: "1", FirstName: req.FirstName, LastName: req.LastName,
			Message: req.Message, NameColorID: req.NameColorID, EmojiProvider: provider,
			AvatarBase64: req.AvatarBase64, MediaBase64: req.MediaBase64, MediaType: req.MediaType,
			ReplySender: req.ReplySender, ReplyMessage: req.ReplyMessage,
			ReplySenderColor: req.ReplySenderColor, ReplyEntities: req.ReplyEntities,
			CustomEmojiID: req.CustomEmojiID, Entities: req.Entities,
			IsSticker: isSticker(quoter.MessageInput{IsSticker: req.IsSticker, MediaType: req.MediaType}),
			ForwardName: req.ForwardName, IsAbsoluteLast: true,
		}}
	}
	if len(msgs) == 0 {
		writeJSON(w, 400, errMap("No messages provided"))
		return
	}

	buf, err := quoter.CreateImage(msgs, useWebP)
	if err != nil {
		log.Printf("❌ Error generating image: %v", err)
		writeJSON(w, 500, map[string]string{"error": "Failed to generate quote image", "detail": err.Error()})
		return
	}
	if useWebP {
		w.Header().Set("Content-Type", "image/webp")
	} else {
		w.Header().Set("Content-Type", "image/png")
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(buf)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, errMap("POST required"))
		return
	}
	if h.updatePassword == "" {
		log.Println("⚠️  Update attempt blocked — UPDATE_PASSWORD not configured")
		writeJSON(w, 503, map[string]string{
			"error": "Update endpoint disabled",
			"details": "Server administrator must set UPDATE_PASSWORD env variable",
		})
		return
	}
	var body struct{ Password string `json:"password"` }
	json.NewDecoder(r.Body).Decode(&body)
	submitted := body.Password
	if submitted == "" {
		submitted = r.Header.Get("X-Update-Password")
	}
	if submitted == "" {
		log.Printf("🚫 Update attempt without password from IP: %s", r.RemoteAddr)
		writeJSON(w, 401, map[string]string{
			"error": "Password required",
			"details": "Provide password in request body as \"password\" or X-Update-Password header",
		})
		return
	}
	if !safeCompare(submitted, h.updatePassword) {
		log.Printf("🚫 Update attempt with WRONG password from IP: %s", r.RemoteAddr)
		time.Sleep(1500 * time.Millisecond)
		writeJSON(w, 403, errMap("Invalid password"))
		return
	}
	log.Printf("🔄 Authorized update request from IP: %s", r.RemoteAddr)
	cmd := exec.Command("git", "pull")
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("❌ Git pull failed: %v", err)
		writeJSON(w, 500, map[string]string{"error": "Update failed", "details": err.Error()})
		return
	}
	log.Printf("✅ Git pull success: %s", string(out))
	writeJSON(w, 200, map[string]string{"message": "Update success. Restarting...", "output": string(out)})
	go func() { time.Sleep(1 * time.Second); log.Println("⚙️ Restarting process now!"); os.Exit(0) }()
}

func errMap(msg string) map[string]string { return map[string]string{"error": msg} }

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func safeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var mismatch byte
	for i := 0; i < len(a); i++ {
		mismatch |= a[i] ^ b[i]
	}
	return mismatch == 0
}