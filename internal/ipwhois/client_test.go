package ipwhois

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestLookupParsesResponseAndRequestsExpectedPath(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/8.8.8.8" {
			t.Errorf("path = %q, want /8.8.8.8", request.URL.Path)
		}
		return response(http.StatusOK, `{"success":true,"ip":"8.8.8.8","city":"Mountain View","country":"United States","latitude":37.4,"longitude":-122.1,"timezone":{"id":"America/Los_Angeles"},"connection":{"asn":15169,"org":"Google LLC","domain":"google.com"}}`), nil
	})}

	report, err := NewClientWithBaseURL(httpClient, "https://mock-ipwhois.test").Lookup(context.Background(), "8.8.8.8")
	if err != nil {
		t.Fatal(err)
	}
	if report.Country != "United States" || report.ASN != "15169" || report.Location != "37.4, -122.1" {
		t.Fatalf("unexpected report: %#v", report)
	}
}

func TestLookupHandlesHTTPAndJSONFailures(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		contains string
	}{
		{"http failure", http.StatusBadGateway, "", "статус 502"},
		{"invalid json", http.StatusOK, "not-json", "JSON-відповідь"},
		{"api failure", http.StatusOK, `{"success":false,"message":"unknown IP"}`, "unknown IP"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return response(test.status, test.body), nil
			})}
			_, err := NewClientWithBaseURL(httpClient, "https://mock-ipwhois.test").Lookup(context.Background(), "8.8.8.8")
			if err == nil || !strings.Contains(err.Error(), test.contains) {
				t.Fatalf("error = %v, want %q", err, test.contains)
			}
		})
	}
}

func TestLookupRespectsContextTimeout(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		select {
		case <-request.Context().Done():
			return nil, request.Context().Err()
		case <-time.After(100 * time.Millisecond):
			return response(http.StatusOK, `{"success":true}`), nil
		}
	})}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := NewClientWithBaseURL(httpClient, "https://mock-ipwhois.test").Lookup(ctx, "8.8.8.8")
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
