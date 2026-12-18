package main

import (
	"encoding/json"
	"log"
)

// Message — повідомлення чату: кімната, відправник, текст і час.
type Message struct {
	Room   string `json:"room"`
	Sender string `json:"sender"`
	Text   string `json:"text"`
	Time   string `json:"time"`
}

// Hub — диспетчер: реєструє клієнтів і розсилає повідомлення в межах кімнат.
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
}

// NewHub створює Hub.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run — головний цикл диспетчера (запускається в окремій горутині).
// Лише ця горутина працює з мапою clients, тому мʼютекс не потрібен.
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true

		case c := <-h.unregister:
			if h.clients[c] {
				delete(h.clients, c)
				close(c.send)
				log.Printf("[WS] Клієнт %s залишив кімнату [%s]", c.addr, c.room)
			}

		case m := <-h.broadcast:
			data, err := json.Marshal(m)
			if err != nil {
				log.Printf("[HUB] помилка серіалізації: %v", err)
				continue
			}
			log.Printf("[HUB BROADCAST] [Кімната: %s] Отримано повідомлення: %q", m.Room, m.Text)
			delivered := 0
			for c := range h.clients {
				if c.room != m.Room {
					continue // повідомлення лише для тієї ж кімнати
				}
				select {
				case c.send <- data:
					delivered++
				default:
					// буфер клієнта переповнений — вважаємо його завислим
					close(c.send)
					delete(h.clients, c)
				}
			}
			log.Printf("[HUB BROADCAST] Сповіщено клієнтів у кімнаті [%s]: %d", m.Room, delivered)
		}
	}
}
