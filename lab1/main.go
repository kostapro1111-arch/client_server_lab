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
