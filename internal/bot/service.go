package bot

import (
	"context"
	"fmt"
	"strings"
	"time"

	"telegram-ip-analyzer-go/internal/iputil"
	"telegram-ip-analyzer-go/internal/ipwhois"
	"telegram-ip-analyzer-go/internal/store"
)

const startText = "Вітаю! Я надаю довідку про публічні IP-адреси.\n\nНадішліть IPv4 або IPv6, наприклад:\n8.8.8.8\n2001:4860:4860::8888\n\n/history — останні перевірки."

// LookupClient isolates the external IP information provider for tests.
type LookupClient interface {
	Lookup(context.Context, string) (ipwhois.Report, error)
}

// Service contains the application rules behind the Telegram interface.
type Service struct {
	lookup  LookupClient
	memory  *store.Memory
	timeout time.Duration
}

func NewService(lookup LookupClient, memory *store.Memory, timeout time.Duration) *Service {
	return &Service{lookup: lookup, memory: memory, timeout: timeout}
}

// Response returns the message that should be sent to the current Telegram user.
func (service *Service) Response(parent context.Context, userID int64, text string) string {
	switch strings.TrimSpace(text) {
	case "/start":
		return startText
	case "/history":
		return formatHistory(service.memory.History(userID))
	default:
		return service.analyzeIP(parent, userID, text)
	}
}

func (service *Service) analyzeIP(parent context.Context, userID int64, rawIP string) string {
	addr, status := iputil.Classify(rawIP)
	switch status {
	case iputil.Invalid:
		return "Некоректний формат IP-адреси. Надішліть IPv4 або IPv6, наприклад 8.8.8.8."
	case iputil.Private:
		return "Це приватна або локальна IP-адреса. З міркувань безпеки її не буде надіслано до зовнішнього API."
	}

	ip := addr.String()
	if report, ok := service.memory.Get(ip); ok {
		service.memory.AddHistory(userID, store.HistoryEntry{IP: ip, Country: report.Country, Cached: true, At: time.Now()})
		return formatReport(report, true)
	}

	ctx, cancel := context.WithTimeout(parent, service.timeout)
	defer cancel()

	report, err := service.lookup.Lookup(ctx, ip)
	if err != nil {
		return "Не вдалося отримати дані про IP-адресу. Спробуйте ще раз пізніше."
	}

	service.memory.Set(ip, report)
	service.memory.AddHistory(userID, store.HistoryEntry{IP: ip, Country: report.Country, At: time.Now()})
	return formatReport(report, false)
}

func formatReport(report ipwhois.Report, fromCache bool) string {
	cacheNote := ""
	if fromCache {
		cacheNote = "\nДжерело: кеш"
	}

	return fmt.Sprintf(
		"Довідка про IP-адресу\n\nIP-адреса: %s\nМісто: %s\nРегіон: %s\nКраїна: %s\nКоординати: %s\nЧасовий пояс: %s\nОрганізація: %s\nASN: %s\nДомен: %s%s",
		available(report.IP), available(report.City), available(report.Region), available(report.Country),
		available(report.Location), available(report.Timezone), available(report.Organization),
		available(report.ASN), available(report.Domain), cacheNote,
	)
}

func formatHistory(entries []store.HistoryEntry) string {
	if len(entries) == 0 {
		return "Історія перевірок порожня."
	}

	var builder strings.Builder
	builder.WriteString("Останні перевірки:\n")
	for index, entry := range entries {
		cacheMark := ""
		if entry.Cached {
			cacheMark = " (кеш)"
		}
		fmt.Fprintf(&builder, "%d. %s — %s, %s%s\n", index+1, entry.IP, available(entry.Country), entry.At.Format("02.01 15:04"), cacheMark)
	}

	return strings.TrimSpace(builder.String())
}

func available(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Недоступно"
	}
	return value
}
