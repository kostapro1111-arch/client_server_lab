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
