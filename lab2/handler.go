package main

import (
	"bufio"
	"fmt"
	"log"
	"strings"
	"time"
)

const helpText = "[ПОМИЛКА] Невідома команда. Доступні: ECHO <текст>, TIME, BROADCAST|MSG <текст>, CLOSE|QUIT"

// splitCommand розділяє рядок на команду та аргумент.
func splitCommand(line string) (cmd, arg string) {
	cmd, arg, _ = strings.Cut(line, " ")
	return strings.ToUpper(cmd), strings.TrimSpace(arg)
}

// handleConnection обслуговує одного клієнта (виконується в окремій горутині).
func (s *Server) handleConnection(c *Client) {
	defer s.wg.Done()
	defer c.conn.Close()

	s.add(c)
	defer func() {
		s.remove(c) // гарантоване видалення зі списку
		if !s.shuttingDown.Load() {
			log.Printf("[ВІДКЛЮЧЕННЯ] Клієнт вийшов: %s", c.addr)
			s.Broadcast("[СИСТЕМА] Клієнт вийшов: "+c.addr, c)
		}
	}()

	log.Printf("[ПІДКЛЮЧЕННЯ] Новий клієнт підключився: %s", c.addr)
	_ = c.Send("[СЕРВЕР] Ласкаво просимо до мережевого сервісу диспетчеризації!")
	s.Broadcast("[СИСТЕМА] Підключився новий клієнт: "+c.addr, c)

	reader := bufio.NewReader(c.conn)
	for {
		line, err := reader.ReadString('\n') // межі повідомлень — символ '\n'
		if err != nil {
			return // клієнт розірвав з'єднання або сервер закрив сокет
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		cmd, arg := splitCommand(line)
		switch cmd {
		case "ECHO":
			_ = c.Send("[ECHO]: " + arg)
		case "TIME":
			_ = c.Send("[TIME]: " + time.Now().Format(time.RFC3339))
		case "BROADCAST", "MSG":
			if arg == "" {
				_ = c.Send("[ПОМИЛКА] Вкажіть текст: BROADCAST <повідомлення>")
				continue
			}
			log.Printf("[РОЗСИЛКА] Від %s -> %q", c.addr, arg)
			n := s.Broadcast(fmt.Sprintf("[СПОВІЩЕННЯ від %s]: %s", c.addr, arg), c)
			_ = c.Send(fmt.Sprintf("[OK] Повідомлення розіслано клієнтам: %d", n))
		case "CLOSE", "QUIT":
			_ = c.Send("[СЕРВЕР] До побачення!")
			return
		default:
			_ = c.Send(helpText)
		}
	}
}
