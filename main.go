package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"telegram-ip-analyzer-go/internal/bot"
	"telegram-ip-analyzer-go/internal/config"
	"telegram-ip-analyzer-go/internal/ipwhois"
	"telegram-ip-analyzer-go/internal/store"
	"telegram-ip-analyzer-go/internal/telegram"
)

const (
	cacheTTL       = 10 * time.Minute
	historyLimit   = 10
	requestTimeout = 8 * time.Second
)

func main() {
	if err := config.LoadEnvFile(".env"); err != nil {
		log.Fatalf("Не вдалося прочитати .env: %v", err)
	}

	telegramToken := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if telegramToken == "" {
		log.Fatal("Потрібно задати TELEGRAM_BOT_TOKEN у змінній середовища або файлі .env.")
	}

	httpClient := &http.Client{Timeout: requestTimeout + time.Second}
	telegramClient := telegram.NewClient(telegramToken, httpClient)
	service := bot.NewService(ipwhois.NewClient(httpClient), store.NewMemory(cacheTTL, historyLimit), requestTimeout)

	log.Println("Бот запущений та очікує повідомлення.")
	if err := runPolling(context.Background(), telegramClient, service); err != nil {
		log.Fatal(err)
	}
}

func runPolling(ctx context.Context, telegramClient *telegram.Client, service *bot.Service) error {
	var offset int64
	for {
		nextOffset, err := processUpdatesOnce(ctx, telegramClient, service, offset)
		if err != nil {
			log.Printf("Помилка отримання оновлень Telegram: %v", err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(3 * time.Second):
			}
			continue
		}
		offset = nextOffset
	}
}

// processUpdatesOnce processes one long-polling batch and is exercised by the E2E test.
func processUpdatesOnce(ctx context.Context, telegramClient *telegram.Client, service *bot.Service, offset int64) (int64, error) {
	updates, err := telegramClient.GetUpdates(ctx, offset, 30)
	if err != nil {
		return offset, err
	}

	nextOffset := offset
	for _, update := range updates {
		nextOffset = update.ID + 1
		if update.Message == nil || update.Message.Text == "" {
			continue
		}

		response := service.Response(ctx, update.Message.From.ID, update.Message.Text)
		if err := telegramClient.SendMessage(ctx, update.Message.Chat.ID, response); err != nil {
			return offset, err
		}
	}

	return nextOffset, nil
}
