package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed web
var webFS embed.FS

// newMux збирає маршрути сервера.
func newMux(hub *Hub) (*http.ServeMux, error) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/metrics/stream", MetricsStreamHandler)
	mux.HandleFunc("GET /api/v1/ws", func(w http.ResponseWriter, r *http.Request) {
		ServeWS(hub, w, r)
	})

	static, err := fs.Sub(webFS, "web")
	if err != nil {
		return nil, err
	}
	mux.Handle("GET /", http.FileServer(http.FS(static)))
	return mux, nil
}

func main() {
	log.Println("=== Сервіс реального часу (SSE & WebSockets Gateway) ===")

	hub := NewHub()
	go hub.Run()
	log.Println("[СЕРВЕР] Диспетчер WebSocket Hub успішно запущено")

	mux, err := newMux(hub)
	if err != nil {
		log.Fatalf("[СЕРВЕР] %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("[СЕРВЕР] HTTP-слухач відкрито на порту :%s", port)
	log.Printf("[СЕРВЕР] Вебклієнт: http://localhost:%s/", port)

	// WriteTimeout не задаємо: SSE та WebSocket — довготривалі з'єднання
	srv := &http.Server{Addr: ":" + port, Handler: mux}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("[СЕРВЕР] %v", err)
	}
}
