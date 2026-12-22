package telegram

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

func mockHTTPResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestGetUpdatesAndSendMessage(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/bot-test/getUpdates":
			if request.URL.Query().Get("offset") != "12" || request.URL.Query().Get("timeout") != "1" {
				t.Fatalf("unexpected getUpdates query: %s", request.URL.RawQuery)
			}
			return mockHTTPResponse(http.StatusOK, `{"ok":true,"result":[{"update_id":12,"message":{"chat":{"id":5},"from":{"id":7},"text":"/start"}}]}`), nil
		case "/bot-test/sendMessage":
			if err := request.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if request.PostForm.Get("chat_id") != "5" || request.PostForm.Get("text") != "Вітаю" {
				t.Fatalf("unexpected sendMessage form: %#v", request.PostForm)
			}
			return mockHTTPResponse(http.StatusOK, `{"ok":true,"result":{}}`), nil
		default:
			return mockHTTPResponse(http.StatusNotFound, ""), nil
		}
	})}

	client := NewClientWithBaseURL("https://mock-telegram.test/bot-test", httpClient)
	updates, err := client.GetUpdates(context.Background(), 12, 1)
	if err != nil || len(updates) != 1 || updates[0].Message.Text != "/start" {
		t.Fatalf("updates=%#v err=%v", updates, err)
	}
	if err := client.SendMessage(context.Background(), 5, "Вітаю"); err != nil {
		t.Fatal(err)
	}
}

func TestTelegramClientRejectsAPIError(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return mockHTTPResponse(http.StatusOK, `{"ok":false,"description":"invalid request"}`), nil
	})}
	_, err := NewClientWithBaseURL("https://mock-telegram.test/bot-test", httpClient).GetUpdates(context.Background(), 0, 1)
	if err == nil || !strings.Contains(err.Error(), "invalid request") {
		t.Fatalf("unexpected error: %v", err)
	}
}
