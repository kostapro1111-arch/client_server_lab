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
