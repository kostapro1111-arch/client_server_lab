package main

import (
	"net"
	"sync"
	"time"
)

const writeTimeout = 2 * time.Second

// Client — підключений TCP-клієнт. Запис у з'єднання серіалізується м'ютексом,
// бо в нього пишуть і власний обробник, і розсилка з інших горутин.
type Client struct {
	conn    net.Conn
	addr    string
	writeMu sync.Mutex
}

func NewClient(conn net.Conn) *Client {
	return &Client{conn: conn, addr: conn.RemoteAddr().String()}
}

// Send надсилає рядок з термінатором '\n' (з обмеженням часу запису).
func (c *Client) Send(msg string) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	_, err := c.conn.Write([]byte(msg + "\n"))
	return err
}
