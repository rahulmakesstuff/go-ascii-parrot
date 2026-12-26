package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed frames/*.txt
var frameFiles embed.FS

const (
	// \x1b[2J = clear visible screen
	// \x1b[3J = clear scrollback buffer (stops history pile-up)
	// \x1b[H  = move cursor back to top-left (1,1)
	clearAndHome = "\x1b[2J\x1b[3J\x1b[H"
	resetColor   = "\x1b[0m"
)


var prebakedFrames [][]byte

func init() {
	colors := []string{
		"\x1b[31m", "\x1b[33m", "\x1b[32m", "\x1b[36m", "\x1b[34m", "\x1b[35m",
	}

	prebakedFrames = make([][]byte, 10)
	for i := 0; i < 10; i++ {
		data, err := frameFiles.ReadFile(fmt.Sprintf("frames/%d.txt", i))
		if err != nil {
			log.Fatalf("failed to load frame %d.txt: %v", i, err)
		}
		color := colors[i%len(colors)]
		prebakedFrames[i] = []byte(clearAndHome + color + string(data) + resetColor + "\n")
	}
}

func parrotHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	if strings.Contains(r.UserAgent(), "curl") {
		// Enter alternate screen buffer + hide cursor
		_, _ = w.Write([]byte("\x1b[?1049h\x1b[?25l"))
		flusher.Flush()
	}


	ticker := time.NewTicker(70 * time.Millisecond)
	defer ticker.Stop()

	ctx := r.Context()
	i := 0

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := w.Write(prebakedFrames[i]); err != nil {
				return
			}
			flusher.Flush()
			i = (i + 1) % len(prebakedFrames)
		}
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/parrot", parrotHandler)
	mux.HandleFunc("/", parrotHandler)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  30 * time.Second,
	}

	log.Println("Serving ultra-fast dancing parrot on http://localhost:8080/parrot")
	log.Fatal(server.ListenAndServe())
}
