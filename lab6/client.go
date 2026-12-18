package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 45 * time.Second // має бути меншим за pongWait
	maxMessageSize = 4096
	defaultRoom    = "general"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// Client — одне WebSocket-з'єднання.
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte // буферизований канал відправки (256)
	room string
	name string
	addr string
}

// readPump читає повідомлення з сокета та передає їх у Hub.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		// Pong отримано — продовжуємо дедлайн читання
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		log.Printf("[HEARTBEAT] Pong отримано від клієнта %s", c.addr)
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[WS] Клієнт %s: помилка читання: %v", c.addr, err)
			}
			break
		}
		text := strings.TrimSpace(string(data))
		if text == "" {
			continue
		}
		c.hub.broadcast <- Message{
			Room:   c.room,
			Sender: c.name,
			Text:   text,
			Time:   time.Now().Format(time.RFC3339),
		}
	}
}

// writePump записує повідомлення з c.send у сокет і надсилає Ping.
// Лише ця горутина пише в з'єднання, тому записи потокобезпечні.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub закрив канал
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
			log.Printf("[HEARTBEAT] Ping надіслано клієнту %s", c.addr)
		}
	}
}

// ServeWS — обробник GET /api/v1/ws?room=...&name=...
func ServeWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] Upgrade failed: %v", err)
		return
	}

	room := strings.TrimSpace(r.URL.Query().Get("room"))
	if room == "" {
		room = defaultRoom
	}
	if len(room) > 32 {
		room = room[:32]
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = r.RemoteAddr
	}
	if len(name) > 32 {
		name = name[:32]
	}

	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
		room: room,
		name: name,
		addr: r.RemoteAddr,
	}
	hub.register <- client
	log.Printf("[WS] Новий клієнт підключився до кімнати [%s]: %s", room, client.addr)

	go client.writePump()
	client.readPump() // блокує до розриву з'єднання
}
