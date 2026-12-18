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
=======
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

>>>>>>> 482bdc4c879f9e83b8dd7107f4b9c4dc52e8b1a4
}
