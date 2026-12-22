package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"telegram-ip-analyzer-go/internal/bot"
	"telegram-ip-analyzer-go/internal/ipwhois"
	"telegram-ip-analyzer-go/internal/store"
	"telegram-ip-analyzer-go/internal/telegram"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

type result struct {
	Operations  int     `json:"operations"`
	Concurrency int     `json:"concurrency"`
	Successes   int     `json:"successes"`
	Errors      int     `json:"errors"`
	DurationMS  float64 `json:"duration_ms"`
	P95MS       float64 `json:"p95_ms"`
	Throughput  float64 `json:"throughput_operations_per_second"`
	LimitMS     float64 `json:"p95_limit_ms"`
	Passed      bool    `json:"passed"`
}

func main() {
	operations := flag.Int("operations", 120, "number of simulated bot operations")
	concurrency := flag.Int("concurrency", 10, "number of concurrent workers")
	maxP95 := flag.Duration("max-p95", time.Second, "maximum permitted p95 duration")
	output := flag.String("output", "", "optional JSON result file")
	flag.Parse()

	if *operations < 1 || *concurrency < 1 || *maxP95 <= 0 {
		fmt.Fprintln(os.Stderr, "operations, concurrency and max-p95 must be positive")
		os.Exit(2)
	}

	httpClient := &http.Client{Transport: roundTripFunc(localTransport)}
	service := bot.NewService(ipwhois.NewClientWithBaseURL(httpClient, "https://mock-ipwhois.test"), store.NewMemory(time.Minute, 10), time.Second)
	telegramClient := telegram.NewClientWithBaseURL("https://mock-telegram.test/bot-load", httpClient)

	durations := make(chan time.Duration, *operations)
	errors := make(chan error, *operations)
	jobs := make(chan int)
	var workers sync.WaitGroup

	startedAt := time.Now()
	for worker := 0; worker < *concurrency; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for index := range jobs {
				operationStartedAt := time.Now()
				ip := fmt.Sprintf("8.8.8.%d", index%200+1)
				response := service.Response(context.Background(), int64(index%20+1), ip)
				if !strings.Contains(response, "Довідка про IP-адресу") {
					errors <- fmt.Errorf("unexpected response for %s", ip)
					continue
				}
				if err := telegramClient.SendMessage(context.Background(), int64(index%20+1), response); err != nil {
					errors <- err
					continue
				}
				durations <- time.Since(operationStartedAt)
			}
		}()
	}

	for index := 0; index < *operations; index++ {
		jobs <- index
	}
	close(jobs)
	workers.Wait()
	close(durations)
	close(errors)

	elapsed := time.Since(startedAt)
	values := make([]time.Duration, 0, *operations)
	for duration := range durations {
		values = append(values, duration)
	}
	errorCount := 0
	for range errors {
		errorCount++
	}

	p95 := percentile(values, 0.95)
	measurement := result{
		Operations:  *operations,
		Concurrency: *concurrency,
		Successes:   len(values),
		Errors:      errorCount,
		DurationMS:  float64(elapsed.Microseconds()) / 1000,
		P95MS:       float64(p95.Microseconds()) / 1000,
		Throughput:  float64(len(values)) / elapsed.Seconds(),
		LimitMS:     float64(maxP95.Microseconds()) / 1000,
		Passed:      errorCount == 0 && len(values) == *operations && p95 <= *maxP95,
	}

	encoded, err := json.MarshalIndent(measurement, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(encoded))

	if *output != "" {
		if err := os.MkdirAll(filepath.Dir(*output), 0o750); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(*output, encoded, 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if !measurement.Passed {
		os.Exit(1)
	}
}

func localTransport(request *http.Request) (*http.Response, error) {
	switch request.URL.Host {
	case "mock-ipwhois.test":
		ip := strings.TrimPrefix(request.URL.Path, "/")
		body := fmt.Sprintf(`{"success":true,"ip":%q,"country":"Test Country","connection":{"asn":64512,"org":"Test Organization","domain":"test.invalid"}}`, ip)
		return mockResponse(http.StatusOK, body), nil
	case "mock-telegram.test":
		if request.URL.Path == "/bot-load/sendMessage" {
			return mockResponse(http.StatusOK, `{"ok":true,"result":{}}`), nil
		}
	}
	return mockResponse(http.StatusNotFound, `{"ok":false}`), nil
}

func mockResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func percentile(values []time.Duration, fraction float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	sort.Slice(values, func(left, right int) bool { return values[left] < values[right] })
	index := int(math.Ceil(float64(len(values))*fraction)) - 1
	if index < 0 {
		index = 0
	}
	return values[index]
}
