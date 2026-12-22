package store

import (
	"sync"
	"time"

	"telegram-ip-analyzer-go/internal/ipwhois"
)

type HistoryEntry struct {
	IP      string
	Country string
	Cached  bool
	At      time.Time
}

type cacheEntry struct {
	report    ipwhois.Report
	expiresAt time.Time
}

// Memory safely stores short-lived API reports and a bounded history per Telegram user.
type Memory struct {
	mu           sync.RWMutex
	cache        map[string]cacheEntry
	history      map[int64][]HistoryEntry
	cacheTTL     time.Duration
	historyLimit int
}

func NewMemory(cacheTTL time.Duration, historyLimit int) *Memory {
	return &Memory{
		cache:        make(map[string]cacheEntry),
		history:      make(map[int64][]HistoryEntry),
		cacheTTL:     cacheTTL,
		historyLimit: historyLimit,
	}
}

func (memory *Memory) Get(ip string) (ipwhois.Report, bool) {
	memory.mu.RLock()
	entry, found := memory.cache[ip]
	fresh := found && time.Now().Before(entry.expiresAt)
	memory.mu.RUnlock()

	if fresh {
		return entry.report, true
	}
	if found {
		memory.mu.Lock()
		if current, exists := memory.cache[ip]; exists && !time.Now().Before(current.expiresAt) {
			delete(memory.cache, ip)
		}
		memory.mu.Unlock()
	}
	return ipwhois.Report{}, false
}

func (memory *Memory) Set(ip string, report ipwhois.Report) {
	memory.mu.Lock()
	memory.cache[ip] = cacheEntry{report: report, expiresAt: time.Now().Add(memory.cacheTTL)}
	memory.mu.Unlock()
}

func (memory *Memory) AddHistory(userID int64, entry HistoryEntry) {
	memory.mu.Lock()
	entries := append([]HistoryEntry{entry}, memory.history[userID]...)
	if len(entries) > memory.historyLimit {
		entries = entries[:memory.historyLimit]
	}
	memory.history[userID] = entries
	memory.mu.Unlock()
}

func (memory *Memory) History(userID int64) []HistoryEntry {
	memory.mu.RLock()
	entries := memory.history[userID]
	copyOfEntries := append([]HistoryEntry(nil), entries...)
	memory.mu.RUnlock()
	return copyOfEntries
}
