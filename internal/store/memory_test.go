package store

import (
	"sync"
	"testing"
	"time"

	"telegram-ip-analyzer-go/internal/ipwhois"
)

func TestMemoryCacheAndHistory(t *testing.T) {
	memory := NewMemory(time.Minute, 2)
	report := ipwhois.Report{IP: "8.8.8.8", Country: "US"}
	memory.Set(report.IP, report)

	got, ok := memory.Get(report.IP)
	if !ok || got.Country != "US" {
		t.Fatal("expected fresh cached report")
	}

	memory.AddHistory(7, HistoryEntry{IP: "8.8.8.8"})
	memory.AddHistory(7, HistoryEntry{IP: "1.1.1.1"})
	memory.AddHistory(7, HistoryEntry{IP: "9.9.9.9"})
	history := memory.History(7)
	if len(history) != 2 || history[0].IP != "9.9.9.9" {
		t.Fatal("expected last two entries in newest-first order")
	}
}

func TestMemoryConcurrentAccess(t *testing.T) {
	memory := NewMemory(time.Minute, 10)
	var waitGroup sync.WaitGroup

	for index := 0; index < 20; index++ {
		waitGroup.Add(1)
		go func(userID int64) {
			defer waitGroup.Done()
			ip := "8.8.8.8"
			memory.Set(ip, ipwhois.Report{IP: ip, Country: "US"})
			memory.Get(ip)
			memory.AddHistory(userID, HistoryEntry{IP: ip, At: time.Now()})
			memory.History(userID)
		}(int64(index))
	}

	waitGroup.Wait()
}
