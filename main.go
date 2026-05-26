package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/AlexaInc/quotlyliteapi-go/internal/handler"
)

var version = "dev"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "7860"
	}
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "static"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/health":
			if r.URL.Path == "/health" {
				w.WriteHeader(200)
				w.Write([]byte("OK"))
				return
			}
			http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
		default:
			http.NotFound(w, r)
		}
	})

	h := handler.New()
	mux.HandleFunc("/api/generate", h.Generate)
	mux.HandleFunc("/api/update", h.Update)

	log.Printf("\n🚀 Premium Quoter Go Engine v%s — MTProto Direct — http://0.0.0.0:%s\n", version, port)
	if err := http.ListenAndServe("0.0.0.0:"+port, mux); err != nil {
		log.Fatalf("❌ Server failed: %v", err)
	}
}