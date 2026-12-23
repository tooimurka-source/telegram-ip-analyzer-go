package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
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

func transportResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestProcessUpdatesOnceE2E(t *testing.T) {
	t.Fatal("test failure")
	var mutex sync.Mutex
	var apiCalls int
	var sent []url.Values

	httpClient := &http.Client{Timeout: time.Second, Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Host {
		case "mock-ipwhois.test":
			mutex.Lock()
			apiCalls++
			mutex.Unlock()
			if request.URL.Path != "/8.8.8.8" {
				t.Errorf("unexpected IP API path: %s", request.URL.Path)
			}
			return transportResponse(http.StatusOK, `{"success":true,"ip":"8.8.8.8","country":"United States","connection":{"asn":15169,"org":"Google LLC","domain":"google.com"}}`), nil
		case "mock-telegram.test":
			switch request.URL.Path {
			case "/bot-test/getUpdates":
				return transportResponse(http.StatusOK, `{"ok":true,"result":[
					{"update_id":1,"message":{"chat":{"id":10},"from":{"id":7},"text":"/start"}},
					{"update_id":2,"message":{"chat":{"id":10},"from":{"id":7},"text":"8.8.8.8"}},
					{"update_id":3,"message":{"chat":{"id":10},"from":{"id":7},"text":"192.168.1.1"}},
					{"update_id":4,"message":{"chat":{"id":10},"from":{"id":7},"text":"/history"}}
				]}`), nil
			case "/bot-test/sendMessage":
				if err := request.ParseForm(); err != nil {
					t.Fatal(err)
				}
				mutex.Lock()
				sent = append(sent, request.PostForm)
				mutex.Unlock()
				return transportResponse(http.StatusOK, `{"ok":true,"result":{}}`), nil
			}
		}
		return transportResponse(http.StatusNotFound, `{"ok":false}`), nil
	})}

	service := bot.NewService(ipwhois.NewClientWithBaseURL(httpClient, "https://mock-ipwhois.test"), store.NewMemory(time.Minute, 10), time.Second)
	nextOffset, err := processUpdatesOnce(context.Background(), telegram.NewClientWithBaseURL("https://mock-telegram.test/bot-test", httpClient), service, 0)
	if err != nil {
		t.Fatal(err)
	}
	if nextOffset != 5 || apiCalls != 1 {
		t.Fatalf("nextOffset=%d apiCalls=%d, want 5 and 1", nextOffset, apiCalls)
	}
	if len(sent) != 4 {
		t.Fatalf("sent count = %d, want 4", len(sent))
	}

	texts := make([]string, len(sent))
	for index, form := range sent {
		texts[index] = form.Get("text")
	}
	if !strings.Contains(texts[0], "Вітаю") || !strings.Contains(texts[1], "United States") || !strings.Contains(texts[2], "не буде надіслано") || !strings.Contains(texts[3], "8.8.8.8") {
		encoded, _ := json.Marshal(texts)
		t.Fatalf("unexpected messages: %s", encoded)
	}
}
