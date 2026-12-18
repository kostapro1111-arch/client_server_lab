<<<<<<< HEAD
# Практична робота № 2

## Тема: Сокетне програмування та обмін повідомленнями по TCP/UDP

**Виконав:** Кочмар Константин, група КН41  
**Проєкт:** Device & Dispatcher Gateway — мережевий сервіс диспетчеризації та телеметрії
=======
# Практична робота № 1

## Тема: Базові конструкції, структури даних та конкурентність у Go

**Виконав:** Кочмар Константин, група КН41  
**Проєкт:** консольна утиліта HTTP URL Health Checker
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4

---

## Мета роботи

<<<<<<< HEAD
- Опанувати низькорівневе сокетне програмування за допомогою пакета `net`.
- Засвоїти модель сервера «горутина на кожне з'єднання».
- Реалізувати текстовий протокол із розділювачем `\n`.
- Реалізувати потокобезпечну реєстрацію клієнтів та широкомовну розсилку (Broadcast).
- Прийом UDP-датаграм та Graceful Shutdown.
=======
- Опанувати структури (`struct`), методи з одержувачами (receiver) та явне опрацювання помилок (`error`).
- Освоїти інтерфейси та їх неявну реалізацію (качина типізація).
- Засвоїти конкурентність CSP: горутини, `sync.WaitGroup`, `sync.Mutex`.
- Опанувати потокобезпечний обмін даними через канали (`chan`) та їх закриття.
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4

## Структура проєкту

```text
<<<<<<< HEAD
practical-2/
├── go.mod
├── .gitignore
├── README.md
├── main.go            # запуск, сигнали SIGINT/SIGTERM
├── server.go          # Server: слухачі, реєстр клієнтів, Broadcast, Shutdown
├── client.go          # Client: з'єднання + м'ютекс запису
├── handler.go         # протокол команд (ECHO, TIME, BROADCAST/MSG, CLOSE/QUIT)
└── cmd/client/main.go # тестовий клієнт на Go (TCP-термінал та UDP-відправник)
=======
practical-1/
├── go.mod
├── .gitignore
├── README.md
├── checker.go   # CheckResult, інтерфейс Checker, HTTPChecker
├── stats.go     # Summary та потокобезпечна SafeStats (Mutex)
├── runner.go    # RunSequential, RunWithMutex, RunWithChannels
└── main.go      # точка входу, порівняння режимів
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
```

## Інструкція запуску

<<<<<<< HEAD
Потрібен Go 1.22+.

```bash
go run .                  # TCP :9000, UDP :9001
go run -race .            # з детектором гонитви
go run . -tcp :9100 -udp :9101   # інші порти
```

Тестування (кожна команда у окремому терміналі):

```bash
# TCP-клієнти (запустіть 2–3 екземпляри)
nc localhost 9000          # або telnet localhost 9000
go run ./cmd/client -mode tcp -addr localhost:9000     # власний клієнт (працює без nc)

# UDP-телеметрія
nc -u localhost 9001       # потім введіть, наприклад, temp=24.5;press=750
go run ./cmd/client -mode udp -addr localhost:9001 -msg "temp=24.5;press=750"
```

Для кирилиці у Windows cmd виконайте `chcp 65001`. Якщо `nc` немає, використайте власний клієнт або `ncat` (з Nmap).

### Протокол

Повідомлення розділяються символом `\n`.

| Команда | Дія |
|---|---|
| `ECHO <текст>` | відповідь `[ECHO]: <текст>` |
| `TIME` | поточний час сервера (`time.RFC3339`) |
| `BROADCAST <текст>` / `MSG <текст>` | розсилка всім іншим клієнтам |
| `CLOSE` / `QUIT` | прощання та закриття з'єднання |
| інше | повідомлення про помилку та список команд |
=======
Потрібен Go 1.22+ (`go version`).

```bash
go run .          # звичайний запуск
go run -race .    # перевірка на стан гонитви (WARNING: DATA RACE не повинно бути)
```

Утиліті потрібен доступ до інтернету. Для `-race` на Windows потрібен встановлений C-компілятор (gcc), бо детектор використовує CGO.
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4

---

## Хід виконання

<<<<<<< HEAD
### Рівень 1. TCP-сервер команд

- `net.Listen("tcp", ":9000")`, цикл `Accept()`, для кожного клієнта — `go s.handleConnection(...)`.
- Рядки читаються через `bufio.NewReader(conn).ReadString('\n')` та очищаються `strings.TrimSpace`.
- Команда та аргумент розділяються `strings.Cut`, регістр команди не важливий.

### Рівень 2. Реєстр клієнтів та Broadcast

- `Server.clients` — `map[*Client]struct{}`, захищена `sync.RWMutex` (запис — `Lock`, читання — `RLock`).
- Видалення клієнта з реєстру та сповіщення про вихід виконуються у `defer`, тож відбуваються за будь-якого способу завершення.
- `Broadcast` копіює список клієнтів під `RLock` і розсилає вже поза блокуванням, щоб повільний клієнт не блокував реєстр. Для кожного запису встановлено `SetWriteDeadline` (2 с).
- Запис в одне з'єднання кількома горутинами (власний обробник та розсилка) серіалізується м'ютексом `Client.writeMu`, щоб рядки не змішувалися.
- Системні сповіщення про приєднання та вихід клієнтів розсилаються всім іншим.

### Рівень 3. UDP-телеметрія та Graceful Shutdown

- `net.ListenPacket("udp", ":9001")` в окремій горутині; `ReadFrom` у буфер 1024 байти; результат транслюється всім TCP-клієнтам як `[TELEMETRY from <адреса>]: <дані>`.
- `signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)` блокує `main` до сигналу.
- `Shutdown`: встановлює прапорець `shuttingDown`; закриває TCP- та UDP-слухачі (нові клієнти не підключаються, цикли `Accept`/`ReadFrom` завершуються); надсилає всім клієнтам `SERVER_SHUTTING_DOWN` і закриває їх з'єднання; чекає `sync.WaitGroup` (запобіжний таймаут 5 с). Усі горутини (цикли Accept та UDP, обробники клієнтів) враховані у `WaitGroup`, `Add` викликається до `go`.
- Порядок «спочатку слухачі, потім клієнти» обрано навмисно: інакше клієнт, що підключився під час зупинки, не отримав би сповіщення.
=======
### Рівень 1. Структури, методи, послідовний моніторинг

- `go mod init healthchecker` створює модуль.
- `CheckResult` зберігає `URL`, `StatusCode`, `Duration` та `Err`.
- Інтерфейс `Checker` має один метод `Check(url string) CheckResult`. Структура `HTTPChecker` (поле `*http.Client` із таймаутом 5 с) реалізує його неявно, без ключового слова `implements`.
- `Check` міряє час через `time.Now()` / `time.Since()`, мережеву помилку повертає в полі `Err`.
- `RunSequential` опитує 5 адрес (4 реальних та один неіснуючий домен) у циклі.

### Рівень 2. Горутини, WaitGroup, Mutex

- `RunWithMutex` запускає перевірку кожного URL в окремій горутині: `wg.Add(1)` викликається до `go`, `defer wg.Done()` усередині, адреса передається аргументом функції (немає захоплення змінної циклу).
- Спільні лічильники захищені `sync.Mutex` у `SafeStats.Record` (`Lock`/`defer Unlock`); значення читається через `Snapshot()` також під м'ютексом.
- Перевірка `go run -race .` не повинна показувати `WARNING: DATA RACE`.

### Рівень 3. Канали

- `RunWithChannels`: кожна горутина надсилає `CheckResult` у буферизований канал `resultsChan`.
- Окрема горутина-координатор чекає `wg.Wait()` і викликає `close(resultsChan)`.
- Головний потік вичитує результати конструкцією `for res := range resultsChan` і рахує підсумки без м'ютекса.
- У `main` виводиться час послідовного та конкурентного режимів і кратність прискорення.

Статус 404 вважається «успішним з'єднанням» (сервер відповів), як у прикладі з завдання; окремо показано кількість відповідей зі статусом 200. «Помилка» — це лише мережева помилка (немає хоста, таймаут тощо).
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4

---

## Вихідний код

<<<<<<< HEAD
=======
### `checker.go`

```go
package main

import (
	"fmt"
	"net/http"
	"time"
)

// CheckResult зберігає результат опитування однієї адреси.
type CheckResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

// String повертає рядок результату у форматі звіту.
func (r CheckResult) String() string {
	if r.Err != nil {
		return fmt.Sprintf("-> %s: Помилка (%v)", r.URL, r.Err)
	}
	return fmt.Sprintf("-> %s: Status %d %s (час: %v)",
		r.URL, r.StatusCode, http.StatusText(r.StatusCode), r.Duration.Round(time.Millisecond))
}

// Checker абстрагує операцію перевірки ресурсу.
// Будь-який тип із методом Check(string) CheckResult задовольняє його неявно.
type Checker interface {
	Check(url string) CheckResult
}

// HTTPChecker перевіряє адреси через net/http із заданим таймаутом.
type HTTPChecker struct {
	client *http.Client
}

// NewHTTPChecker створює перевіряльник із таймаутом запиту.
func NewHTTPChecker(timeout time.Duration) *HTTPChecker {
	return &HTTPChecker{client: &http.Client{Timeout: timeout}}
}

// Check виконує GET-запит і вимірює його тривалість.
func (c *HTTPChecker) Check(url string) CheckResult {
	start := time.Now()
	resp, err := c.client.Get(url)
	duration := time.Since(start)
	if err != nil {
		return CheckResult{URL: url, Duration: duration, Err: err}
	}
	defer resp.Body.Close()
	return CheckResult{URL: url, StatusCode: resp.StatusCode, Duration: duration}
}
```

### `stats.go`

```go
package main

import "sync"

// Summary — підсумкові лічильники моніторингу.
type Summary struct {
	Total     int // усього перевірено адрес
	Connected int // з'єднання встановлено (відповідь отримано, будь-який статус)
	OK200     int // з них зі статусом 200
	Errors    int // мережеві помилки
}

// Add враховує один результат (без синхронізації — для одного потоку).
func (s *Summary) Add(r CheckResult) {
	s.Total++
	if r.Err != nil {
		s.Errors++
		return
	}
	s.Connected++
	if r.StatusCode == 200 {
		s.OK200++
	}
}

// SafeStats — потокобезпечна обгортка над Summary (захист через sync.Mutex).
type SafeStats struct {
	mu   sync.Mutex
	data Summary
}

// Record безпечно додає результат із довільної горутини.
func (s *SafeStats) Record(r CheckResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Add(r)
}

// Snapshot повертає копію поточних лічильників.
func (s *SafeStats) Snapshot() Summary {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data
}
```

### `runner.go`

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// RunSequential — Рівень 1: послідовне опитування в одному потоці.
func RunSequential(c Checker, urls []string) (Summary, time.Duration) {
	start := time.Now()
	var summary Summary
	for _, url := range urls {
		res := c.Check(url)
		fmt.Println(res)
		summary.Add(res)
	}
	return summary, time.Since(start)
}

// RunWithMutex — Рівень 2: горутини + sync.WaitGroup + захист лічильників через sync.Mutex.
func RunWithMutex(c Checker, urls []string) (Summary, time.Duration) {
	start := time.Now()
	var (
		wg    sync.WaitGroup
		stats SafeStats
	)
	for _, url := range urls {
		wg.Add(1) // лічильник збільшується ДО запуску горутини
		go func(u string) { // адреса передається аргументом, а не береться із замикання
			defer wg.Done()
			res := c.Check(u)
			fmt.Println(res)
			stats.Record(res)
		}(url)
	}
	wg.Wait()
	return stats.Snapshot(), time.Since(start)
}

// RunWithChannels — Рівень 3: результати передаються каналом, а не спільною пам'яттю.
func RunWithChannels(c Checker, urls []string) (Summary, time.Duration) {
	start := time.Now()
	resultsChan := make(chan CheckResult, len(urls))
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			resultsChan <- c.Check(u)
		}(url)
	}

	// Координатор: чекає завершення всіх горутин і закриває канал.
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Головний потік вичитує результати до закриття каналу.
	var summary Summary
	for res := range resultsChan {
		fmt.Println(res)
		summary.Add(res)
	}
	return summary, time.Since(start)
}
```

>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
### `main.go`

```go
package main

import (
<<<<<<< HEAD
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.SetFlags(0)
	tcpAddr := flag.String("tcp", ":9000", "адреса TCP-слухача")
	udpAddr := flag.String("udp", ":9001", "адреса UDP-слухача")
	flag.Parse()

	srv := NewServer()
	if err := srv.Start(*tcpAddr, *udpAddr); err != nil {
		log.Fatalf("[СЕРВЕР] Помилка запуску: %v", err)
	}
	fmt.Printf("=== Мережевий сервіс диспетчеризації (TCP: %s, UDP: %s) ===\n",
		portOf(srv.tcpListener.Addr()), portOf(srv.udpConn.LocalAddr()))

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)
	<-stopChan // блокування до Ctrl+C або SIGTERM

	log.Println("\n[СЕРВЕР] Отримано сигнал завершення роботи. Запуск Graceful Shutdown...")
	srv.Shutdown()
}
```

### `server.go`

```go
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
```

### `client.go`

```go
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
```

### `handler.go`

```go
package main

import (
	"bufio"
	"fmt"
	"log"
=======
	"fmt"
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
	"strings"
	"time"
)

<<<<<<< HEAD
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
```

### `cmd/client/main.go`

```go
// Тестовий клієнт: TCP-термінал або відправник UDP-датаграм.
//
//	go run ./cmd/client -mode tcp -addr localhost:9000
//	go run ./cmd/client -mode udp -addr localhost:9001 -msg "temp=24.5;press=750"
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func main() {
	mode := flag.String("mode", "tcp", "режим: tcp або udp")
	addr := flag.String("addr", "localhost:9000", "адреса сервера host:port")
	msg := flag.String("msg", "", "вміст UDP-датаграми")
	flag.Parse()

	switch *mode {
	case "tcp":
		runTCP(*addr)
	case "udp":
		runUDP(*addr, *msg)
	default:
		log.Fatalf("невідомий режим %q (tcp або udp)", *mode)
	}
}

func runTCP(addr string) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("не вдалося підключитися: %v", err)
	}
	defer conn.Close()

	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(os.Stdout, conn) // виводимо все, що надсилає сервер
		fmt.Println("[КЛІЄНТ] З'єднання закрито сервером")
		close(done)
	}()

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			if _, err := fmt.Fprintf(conn, "%s\n", scanner.Text()); err != nil {
				return
			}
		}
		conn.Close() // кінець введення (Ctrl+Z / Ctrl+D)
	}()

	<-done
}

func runUDP(addr, msg string) {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		log.Fatalf("помилка UDP: %v", err)
	}
	defer conn.Close()
	n, err := conn.Write([]byte(msg))
	if err != nil {
		log.Fatalf("не вдалося надіслати: %v", err)
	}
	fmt.Printf("[КЛІЄНТ] Надіслано %d байт на %s\n", n, addr)
=======
func printReport(title string, s Summary, elapsed time.Duration) {
	fmt.Println(strings.Repeat("=", 42))
	fmt.Printf("%s:\n", title)
	fmt.Printf("- Усього перевірено адрес: %d\n", s.Total)
	fmt.Printf("- Успішних з'єднань: %d (зі статусом 200: %d)\n", s.Connected, s.OK200)
	fmt.Printf("- Мережевих помилок: %d\n", s.Errors)
	fmt.Printf("- Загальний час роботи: %v\n", elapsed.Round(time.Millisecond))
	fmt.Println(strings.Repeat("=", 42))
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://github.com",
		"https://httpbin.org/status/404",
		"https://example.com",
		"https://invalid-fake-host-test.org",
	}

	// Залежимо від інтерфейсу Checker, а не від конкретного типу.
	var checker Checker = NewHTTPChecker(5 * time.Second)

	fmt.Println("=== HTTP URL Health Checker ===")

	fmt.Println("\n[Рівень 1. Послідовна перевірка адрес...]")
	seqSummary, seqTime := RunSequential(checker, urls)
	printReport("ПІДСУМОК (послідовно)", seqSummary, seqTime)

	fmt.Println("\n[Рівень 2. Горутини + WaitGroup + Mutex...]")
	mutexSummary, mutexTime := RunWithMutex(checker, urls)
	printReport("ПІДСУМОК (Mutex)", mutexSummary, mutexTime)

	fmt.Println("\n[Рівень 3. Конкурентна перевірка через канали...]")
	chSummary, chTime := RunWithChannels(checker, urls)

	fmt.Println()
	fmt.Println(strings.Repeat("=", 42))
	fmt.Println("ПІДСУМКОВИЙ ЗВІТ МОНІТОРИНГУ:")
	fmt.Printf("- Усього перевірено адрес: %d\n", chSummary.Total)
	fmt.Printf("- Успішних з'єднань: %d (зі статусом 200: %d)\n", chSummary.Connected, chSummary.OK200)
	fmt.Printf("- Мережевих помилок: %d\n", chSummary.Errors)
	fmt.Printf("- Загальний час роботи: %v (проти %v у послідовному режимі)\n",
		chTime.Round(time.Millisecond), seqTime.Round(time.Millisecond))
	if chTime > 0 {
		fmt.Printf("- Прискорення: у %.1f раза\n", float64(seqTime)/float64(chTime))
	}
	fmt.Println(strings.Repeat("=", 42))

>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
}
```

---

## Результат роботи програми

<<<<<<< HEAD
> Вставте власний вивід після запуску.

### Консоль сервера

```text
(вставте вивід: старт, підключення клієнтів, розсилка, UDP-телеметрія, Graceful Shutdown)
```

### Консоль клієнта

```text
(вставте вивід: ECHO, TIME, повідомлення від інших клієнтів, TELEMETRY, SERVER_SHUTTING_DOWN)
=======
> Результат залежить від мережі. Після запуску вставте сюди власний вивід.

### `go run .`

```text
(вставте вивід програми)
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
```

### `go run -race .`

```text
<<<<<<< HEAD
(вставте підтвердження: попереджень WARNING: DATA RACE немає)
=======
(вставте вивід — без повідомлень WARNING: DATA RACE)
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
```

---

## Відповіді на контрольні питання

<<<<<<< HEAD
1. **TCP vs UDP.** TCP — потоковий, зі встановленням з'єднання: `net.Listen` → `Accept()` дає `net.Conn` для кожного клієнта, дані читаються як потік байтів, є гарантії доставки та порядку. UDP — датаграмний, без з'єднання: `net.ListenPacket` дає `PacketConn`, `ReadFrom` повертає окрему датаграму та адресу відправника, доставка й порядок не гарантуються.
2. **Межі повідомлень у TCP.** TCP передає безперервний потік байтів: одне повідомлення може прийти кількома частинами, а кілька повідомлень — разом. Тому на прикладному рівні потрібні розділювач (як `\n` у цій роботі) або префікс довжини, за яким приймач знаходить межі.
3. **Горутина на з'єднання.** Горутини легковажні (стек із кількох КБ, динамічний ріст) і мультиплексуються планувальником Go на малій кількості потоків ОС; блокуюче читання з сокета лише паркує горутину, не займаючи потік. Тому код простий (послідовний) і масштабується на тисячі клієнтів, на відміну від потоку ОС на кожне з'єднання.
4. **Mutex для списку клієнтів.** Карта в Go небезпечна для одночасного запису/читання: це призводить до гонитви даних, `fatal error: concurrent map writes` або втрати/пошкодження записів. `RWMutex` дозволяє багатьом горутинам читати одночасно (розсилка), а запис (додавання/видалення) робить ексклюзивним.
5. **Коли UDP кращий.** Телеметрія та сенсори (старі показники швидко втрачають значення), голос і відео в реальному часі, онлайн-ігри, DNS, широкомовні/мультикаст-розсилки — коли важлива мала затримка і допустимі втрати окремих пакетів.
6. **Сигнали та Graceful Shutdown.** `signal.Notify` пересилає сигнали ОС (SIGINT, SIGTERM) у канал `chan os.Signal`; програма блокується на читанні з нього і при отриманні запускає процедуру зупинки. Graceful Shutdown потрібен, щоб клієнти отримали сповіщення, з'єднання закрились коректно, а активні обробники завершились без втрати даних та обривів.
7. **Клієнти на інших мовах.** Так. Сервер взаємодіє по стандартних TCP/UDP з текстовим протоколом (команди, розділені `\n`), тому будь-який клієнт (C# WPF/Avalonia, JavaFX, мобільний, веб-клієнт через проксі), що дотримується протоколу, працюватиме з Go-сервером незалежно від мови реалізації.
=======
1. **Неявні інтерфейси.** У Java/C# клас явно оголошує `implements`/`: IFoo`. У Go тип задовольняє інтерфейс автоматично, якщо має всі його методи; інтерфейс може бути оголошений пізніше й навіть в іншому пакеті. Це зменшує зв'язність і дозволяє описувати інтерфейс там, де він використовується.
2. **Value vs pointer receiver.** Value receiver отримує копію значення, тому зміни полів не видно ззовні. Pointer receiver отримує вказівник, може змінювати оригінал і не копіює велику структуру. Якщо в типі є хоча б один pointer receiver, зазвичай усі методи роблять pointer. Набір методів значення `T` містить лише value-методи, а `*T` — обидва види.
3. **Горутини та потоки ОС.** Горутина стартує зі стеком близько 2–4 КБ, який динамічно росте, і керується планувальником Go (GMP), що мультиплексує багато горутин на кількох потоках ОС. Потік ОС має фіксований стек порядку мегабайта й дорогі створення та перемикання контексту, тому 1000 таких потоків значно важчі.
4. **Race condition.** Це ситуація, коли результат залежить від порядку виконання потоків, що без синхронізації одночасно звертаються до спільних даних (хоча б один пише). Прапорець `-race` вмикає детектор, який під час виконання відстежує доступи до пам'яті та виводить `WARNING: DATA RACE` зі стеками обох звернень.
5. **`sync.WaitGroup`.** Очікує завершення групи горутин: `Add(n)` збільшує лічильник, `Done()` зменшує, `Wait()` блокує до нуля. `Add` має передувати `go`, інакше горутина може не встигнути збільшити лічильник, і `Wait()` завершиться передчасно (або виникне гонитва).
6. **Mutex vs канал.** М'ютекс захищає спільну пам'ять: кілька горутин звертаються до одних даних по черзі. Канал передає володіння даними: одна горутина відправляє значення, інша отримує, тож спільного стану немає (принцип «діліться пам'яттю, спілкуючись»). Mutex простіший для лічильників, канали зручні для потоків даних та координації.
7. **Закритий канал.** Надсилання в закритий канал викликає `panic: send on closed channel`. Повторне `close` також викликає `panic: close of closed channel`. Читання із закритого каналу не панікує: повертає залишки буфера, а потім нульове значення (`ok == false`).
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4

---

## Висновки

<<<<<<< HEAD
Реалізовано багатопотоковий TCP-сервер команд із потокобезпечним реєстром клієнтів і широкомовною розсилкою, прийом UDP-телеметрії з трансляцією всім TCP-клієнтам та плавне завершення роботи за сигналами ОС. Додано власний тестовий клієнт на Go для перевірки без сторонніх утиліт.
=======
Створено консольну утиліту моніторингу HTTP-адрес із послідовним, мʼютексним та канальним режимами. Реалізовано структури й інтерфейс із неявною реалізацією, горутини з `sync.WaitGroup`, захист стану `sync.Mutex`, передачу результатів через канали та порівняння швидкодії: конкурентний режим працює приблизно за час найповільнішого запиту замість суми часів усіх запитів.
>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
