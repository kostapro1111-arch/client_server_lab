package main

import (
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

func main() {
	mux := http.NewServeMux()

	// HLS media files
	mux.Handle("/hls/", hlsHandler(http.StripPrefix("/hls/", http.FileServer(http.Dir("hls")))))

	// Static demo page
	mux.Handle("/", http.FileServer(http.Dir("static")))

	addr := ":8080"
	log.Printf("[SERVER] Media streaming server started on http://localhost%s", addr)
	log.Printf("[SERVER] Playlist: http://localhost%s/hls/playlist.m3u8", addr)
	log.Printf("[SERVER] Player:   http://localhost%s/", addr)
	if err := http.ListenAndServe(addr, loggingMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}

func hlsHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")

		ext := strings.ToLower(filepath.Ext(r.URL.Path))
		switch ext {
		case ".m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Header().Set("Cache-Control", "no-cache")
		case ".ts":
			w.Header().Set("Content-Type", "video/MP2T")
			w.Header().Set("Cache-Control", "max-age=3600")
		}

		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		ct := rw.Header().Get("Content-Type")
		log.Printf("[HTTP] %s %s %d OK Content-Type: %s", r.Method, r.URL.Path, rw.status, ct)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
