# Практична робота № 1

## Тема: Базові конструкції, структури даних та конкурентність у Go

**Виконав:** Кочмар Константин, група КН41  
**Проєкт:** консольна утиліта HTTP URL Health Checker

---

## Мета роботи

- Опанувати структури (`struct`), методи з одержувачами (receiver) та явне опрацювання помилок (`error`).
- Освоїти інтерфейси та їх неявну реалізацію (качина типізація).
- Засвоїти конкурентність CSP: горутини, `sync.WaitGroup`, `sync.Mutex`.
- Опанувати потокобезпечний обмін даними через канали (`chan`) та їх закриття.

## Структура проєкту

```text
practical-1/
├── go.mod
├── .gitignore
├── README.md
├── checker.go   # CheckResult, інтерфейс Checker, HTTPChecker
├── stats.go     # Summary та потокобезпечна SafeStats (Mutex)
├── runner.go    # RunSequential, RunWithMutex, RunWithChannels
└── main.go      # точка входу, порівняння режимів
```

## Інструкція запуску

Потрібен Go 1.22+ (`go version`).

```bash
go run .          # звичайний запуск
go run -race .    # перевірка на стан гонитви (WARNING: DATA RACE не повинно бути)
```

Утиліті потрібен доступ до інтернету. Для `-race` на Windows потрібен встановлений C-компілятор (gcc), бо детектор використовує CGO.

---

## Хід виконання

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

---

## Вихідний код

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

### `main.go`

```go
package main

import (
	"fmt"
	"strings"
	"time"
)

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

}
```

---

## Результат роботи програми

> Результат залежить від мережі. Після запуску вставте сюди власний вивід.

### `go run .`

```text
(вставте вивід програми)
```

### `go run -race .`

```text
(вставте вивід — без повідомлень WARNING: DATA RACE)
```

---

## Відповіді на контрольні питання

1. **Неявні інтерфейси.** У Java/C# клас явно оголошує `implements`/`: IFoo`. У Go тип задовольняє інтерфейс автоматично, якщо має всі його методи; інтерфейс може бути оголошений пізніше й навіть в іншому пакеті. Це зменшує зв'язність і дозволяє описувати інтерфейс там, де він використовується.
2. **Value vs pointer receiver.** Value receiver отримує копію значення, тому зміни полів не видно ззовні. Pointer receiver отримує вказівник, може змінювати оригінал і не копіює велику структуру. Якщо в типі є хоча б один pointer receiver, зазвичай усі методи роблять pointer. Набір методів значення `T` містить лише value-методи, а `*T` — обидва види.
3. **Горутини та потоки ОС.** Горутина стартує зі стеком близько 2–4 КБ, який динамічно росте, і керується планувальником Go (GMP), що мультиплексує багато горутин на кількох потоках ОС. Потік ОС має фіксований стек порядку мегабайта й дорогі створення та перемикання контексту, тому 1000 таких потоків значно важчі.
4. **Race condition.** Це ситуація, коли результат залежить від порядку виконання потоків, що без синхронізації одночасно звертаються до спільних даних (хоча б один пише). Прапорець `-race` вмикає детектор, який під час виконання відстежує доступи до пам'яті та виводить `WARNING: DATA RACE` зі стеками обох звернень.
5. **`sync.WaitGroup`.** Очікує завершення групи горутин: `Add(n)` збільшує лічильник, `Done()` зменшує, `Wait()` блокує до нуля. `Add` має передувати `go`, інакше горутина може не встигнути збільшити лічильник, і `Wait()` завершиться передчасно (або виникне гонитва).
6. **Mutex vs канал.** М'ютекс захищає спільну пам'ять: кілька горутин звертаються до одних даних по черзі. Канал передає володіння даними: одна горутина відправляє значення, інша отримує, тож спільного стану немає (принцип «діліться пам'яттю, спілкуючись»). Mutex простіший для лічильників, канали зручні для потоків даних та координації.
7. **Закритий канал.** Надсилання в закритий канал викликає `panic: send on closed channel`. Повторне `close` також викликає `panic: close of closed channel`. Читання із закритого каналу не панікує: повертає залишки буфера, а потім нульове значення (`ok == false`).

---

## Висновки

Створено консольну утиліту моніторингу HTTP-адрес із послідовним, мʼютексним та канальним режимами. Реалізовано структури й інтерфейс із неявною реалізацією, горутини з `sync.WaitGroup`, захист стану `sync.Mutex`, передачу результатів через канали та порівняння швидкодії: конкурентний режим працює приблизно за час найповільнішого запиту замість суми часів усіх запитів.
