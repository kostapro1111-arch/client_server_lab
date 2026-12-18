package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func startServer(t *testing.T) *httptest.Server {
	t.Helper()
	hub := NewHub()
	go hub.Run()
	mux, err := newMux(hub)
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(mux)
}

func dial(t *testing.T, srv *httptest.Server, query string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/ws" + query
	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSSEStream(t *testing.T) {
	srv := startServer(t)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/v1/metrics/stream", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q", ct)
	}
	r := bufio.NewReader(resp.Body)
	for i := 0; i < 2; i++ {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(line, "data: ") {
			t.Fatalf("неочікуваний рядок: %q", line)
		}
		var m Metrics
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &m); err != nil || m.Goroutines == 0 {
			t.Fatalf("некоректні метрики: %q err=%v", line, err)
		}
		r.ReadString('\n') // порожній рядок-роздільник
	}
}

func TestRoomsIsolation(t *testing.T) {
	srv := startServer(t)
	defer srv.Close()

	a1 := dial(t, srv, "?room=alerts&name=a1")
	defer a1.Close()
	a2 := dial(t, srv, "?room=alerts&name=a2")
	defer a2.Close()
	g1 := dial(t, srv, "") // кімната за замовчуванням: general
	defer g1.Close()
	time.Sleep(200 * time.Millisecond) // дати Hub зареєструвати клієнтів

	if err := a1.WriteMessage(websocket.TextMessage, []byte("Перегрів node-03")); err != nil {
		t.Fatal(err)
	}

	for _, c := range []*websocket.Conn{a1, a2} {
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, data, err := c.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		var m Message
		json.Unmarshal(data, &m)
		if m.Room != "alerts" || m.Text != "Перегрів node-03" || m.Sender != "a1" {
			t.Fatalf("неочікуване повідомлення: %+v", m)
		}
	}

	g1.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	if _, _, err := g1.ReadMessage(); err == nil {
		t.Fatal("клієнт з іншої кімнати не повинен отримувати повідомлення")
	}
}

func TestStaticPage(t *testing.T) {
	srv := startServer(t)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("index: %v %v", err, resp)
	}
	resp.Body.Close()
}
