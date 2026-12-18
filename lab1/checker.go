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
