package bot

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"telegram-ip-analyzer-go/internal/ipwhois"
	"telegram-ip-analyzer-go/internal/store"
)

type fakeLookup struct {
	report ipwhois.Report
	err    error
	calls  int
}

func (lookup *fakeLookup) Lookup(_ context.Context, _ string) (ipwhois.Report, error) {
	lookup.calls++
	return lookup.report, lookup.err
}

func newTestService(lookup *fakeLookup) (*Service, *store.Memory) {
	memory := store.NewMemory(time.Minute, 10)
	return NewService(lookup, memory, time.Second), memory
}

func TestResponseRejectsInvalidAndPrivateAddressesWithoutLookup(t *testing.T) {
	lookup := &fakeLookup{}
	service, _ := newTestService(lookup)

	if response := service.Response(context.Background(), 1, "not-an-ip"); !strings.Contains(response, "Некоректний формат") {
		t.Fatalf("unexpected invalid-IP response: %q", response)
	}
	if response := service.Response(context.Background(), 1, "192.168.1.1"); !strings.Contains(response, "не буде надіслано") {
		t.Fatalf("unexpected private-IP response: %q", response)
	}
	if lookup.calls != 0 {
		t.Fatalf("lookup called %d times for rejected input", lookup.calls)
	}
}

func TestResponseUsesCacheAndKeepsHistoryPerUser(t *testing.T) {
	lookup := &fakeLookup{report: ipwhois.Report{IP: "8.8.8.8", Country: "United States", ASN: "AS15169"}}
	service, memory := newTestService(lookup)

	first := service.Response(context.Background(), 42, "8.8.8.8")
	second := service.Response(context.Background(), 42, "8.8.8.8")
	otherUserHistory := service.Response(context.Background(), 99, "/history")

	if lookup.calls != 1 {
		t.Fatalf("lookup calls = %d, want 1", lookup.calls)
	}
	if strings.Contains(first, "Джерело: кеш") || !strings.Contains(second, "Джерело: кеш") {
		t.Fatalf("cache markers are incorrect: first=%q second=%q", first, second)
	}
	if got := memory.History(42); len(got) != 2 || !got[0].Cached {
		t.Fatalf("unexpected history: %#v", got)
	}
	if otherUserHistory != "Історія перевірок порожня." {
		t.Fatalf("history leaked between users: %q", otherUserHistory)
	}
}

func TestResponseDisplaysUnavailableFieldsAndHandlesLookupError(t *testing.T) {
	lookup := &fakeLookup{report: ipwhois.Report{IP: "1.1.1.1", Country: "Australia"}}
	service, _ := newTestService(lookup)

	response := service.Response(context.Background(), 1, "1.1.1.1")
	if !strings.Contains(response, "Місто: Недоступно") || !strings.Contains(response, "Країна: Australia") {
		t.Fatalf("missing-field formatting failed: %q", response)
	}

	lookup.err = errors.New("controlled API failure")
	response = service.Response(context.Background(), 2, "9.9.9.9")
	if response != "Не вдалося отримати дані про IP-адресу. Спробуйте ще раз пізніше." {
		t.Fatalf("unexpected lookup-error response: %q", response)
	}
}
