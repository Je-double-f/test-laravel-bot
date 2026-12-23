package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"monitor-bot/internal/application/usecases"
	"monitor-bot/internal/delivery/telegram/handlers"
	"monitor-bot/internal/delivery/workers"
	"monitor-bot/internal/infrastructure/clients/backend"
	"monitor-bot/internal/infrastructure/clients/telegram"
)

func main() {
	token, key, url := os.Getenv("TELEGRAM_TOKEN"), os.Getenv("BOT_API_KEY"), os.Getenv("API_BASE_URL")
	if token == "" || len(key) < 32 || url == "" {
		log.Fatal("set TELEGRAM_TOKEN, BOT_API_KEY and API_BASE_URL")
	}
	api := backend.New(url, key)
	tg := telegram.New(token)
	health := usecases.CheckAvailability{API: api, Sender: tg}
	for _, s := range strings.Split(os.Getenv("FALLBACK_CHAT_IDS"), ",") {
		if strings.TrimSpace(s) == "" {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err != nil || id <= 0 {
			log.Fatal("FALLBACK_CHAT_IDS must contain positive private chat IDs")
		}
		health.Fallback = append(health.Fallback, id)
	}
	delivery := usecases.DeliverAlerts{API: api, Sender: tg}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	var wg sync.WaitGroup
	wg.Go(func() { workers.Run(ctx, 30*time.Second, health.Execute, nil) })
	wg.Go(func() {
		workers.Run(ctx, 5*time.Second, delivery.Execute, func(ctx context.Context) { _ = api.Report(ctx, "delivery_failed") })
	})
	wg.Go(func() { handlers.Poll(ctx, tg, handlers.New(api, api), api) })
	log.Print("monitor bot started")
	wg.Wait()
}
