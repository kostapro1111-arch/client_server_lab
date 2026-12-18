package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Server — шлюз диспетчеризації: TCP-команди + UDP-телеметрія.
type Server struct {
	mu      sync.RWMutex
	clients map[*Client]struct{} // активні клієнти; доступ лише під mu

	tcpListener net.Listener
	udpConn     net.PacketConn

	wg           sync.WaitGroup
	shuttingDown atomic.Bool
}

func NewServer() *Server {
	return &Server{clients: make(map[*Client]struct{})}
}

// Start відкриває TCP- та UDP-сокети і запускає цикли обслуговування.
func (s *Server) Start(tcpAddr, udpAddr string) error {
	l, err := net.Listen("tcp", tcpAddr)
	if err != nil {
		return fmt.Errorf("TCP listen: %w", err)
	}
	pc, err := net.ListenPacket("udp", udpAddr)
	if err != nil {
		l.Close()
		return fmt.Errorf("UDP listen: %w", err)
	}
	s.tcpListener, s.udpConn = l, pc

	log.Printf("[СЕРВЕР] TCP-слухач успішно відкрито на порту %s", portOf(l.Addr()))
	log.Printf("[СЕРВЕР] UDP-слухач телеметрії відкрито на порту %s", portOf(pc.LocalAddr()))

	s.wg.Add(2)
	go s.acceptLoop()
	go s.udpLoop()
	return nil
}

// acceptLoop приймає з'єднання; для кожного — окрема горутина.
func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.tcpListener.Accept()
		if err != nil {
			if s.shuttingDown.Load() || errors.Is(err, net.ErrClosed) {
				return
			}
			log.Printf("[ПОМИЛКА] Accept: %v", err)
			time.Sleep(50 * time.Millisecond)
			continue
		}
		s.wg.Add(1) // Add до запуску горутини
		go s.handleConnection(NewClient(conn))
	}
}

// udpLoop читає датаграми та транслює їх усім TCP-клієнтам.
func (s *Server) udpLoop() {
	defer s.wg.Done()
	buf := make([]byte, 1024)
	for {
		n, addr, err := s.udpConn.ReadFrom(buf)
		if err != nil {
			if s.shuttingDown.Load() || errors.Is(err, net.ErrClosed) {
				return
			}
			log.Printf("[ПОМИЛКА] UDP: %v", err)
			time.Sleep(50 * time.Millisecond)
			continue
		}
		data := string(trimLine(buf[:n]))
		log.Printf("[UDP ТЕЛЕМЕТРІЯ] Отримано %d байт від %s -> %q", n, addr, data)
		s.Broadcast(fmt.Sprintf("[TELEMETRY from %s]: %s", addr, data), nil)
	}
}

func (s *Server) add(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients[c] = struct{}{}
}

func (s *Server) remove(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, c)
}

// snapshot повертає копію списку клієнтів (під RLock), щоб не тримати
// блокування під час мережевого введення/виведення.
func (s *Server) snapshot() []*Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*Client, 0, len(s.clients))
	for c := range s.clients {
		list = append(list, c)
	}
	return list
}

// Broadcast надсилає повідомлення всім клієнтам, крім except (може бути nil).
// Повертає кількість клієнтів, яким повідомлення надіслано.
func (s *Server) Broadcast(msg string, except *Client) int {
	sent := 0
	for _, c := range s.snapshot() {
		if c == except {
			continue
		}
		if err := c.Send(msg); err != nil {
			log.Printf("[ПОМИЛКА] Не вдалося надіслати клієнту %s: %v", c.addr, err)
			continue
		}
		sent++
	}
	return sent
}

// Shutdown виконує Graceful Shutdown.
func (s *Server) Shutdown() {
	s.shuttingDown.Store(true)

	// Спочатку закриваємо слухачі, щоб нові клієнти не підключалися під час зупинки.
	s.tcpListener.Close()
	s.udpConn.Close()

	// Сповіщаємо та закриваємо всі активні з'єднання.
	clients := s.snapshot()
	for _, c := range clients {
		_ = c.Send("[СИСТЕМА]: SERVER_SHUTTING_DOWN")
		_ = c.conn.Close()
	}
	log.Printf("[СЕРВЕР] Сповіщено активних клієнтів: %d. З'єднання безпечно закриті.", len(clients))

	// Чекаємо завершення всіх горутин (із запобіжним таймаутом).
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		log.Println("[СЕРВЕР] Увага: не всі горутини завершились за 5 с")
	}
	log.Println("[СЕРВЕР] Роботу сервера успішно завершено.")
}

func portOf(a net.Addr) string {
	_, port, err := net.SplitHostPort(a.String())
	if err != nil {
		return a.String()
	}
	return port
}

func trimLine(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r' || b[len(b)-1] == ' ') {
		b = b[:len(b)-1]
	}
	return b
}
