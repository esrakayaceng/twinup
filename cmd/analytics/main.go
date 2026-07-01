package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"twinup/internal/repository"
	"twinup/internal/usecase"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Analytics Repository başlatma (ClickHouse ve Kafka adresleri ile)
	repo, err := repository.NewAnalyticsRepository("localhost:9000", "default", "twinup_secret", "localhost:9092")
	if err != nil {
		log.Fatalf("Repository başlatılamadı: %v", err)
	}
	defer repo.Close()

	// 2. Usecase enjeksiyonu
	uc := usecase.NewAnalyticsUsecase(repo)

	// 3. Her bir Kafka kanalı için ayrı birer Goroutine (tüketici) tetikliyoruz
	go uc.ConsumeTrafficLights(ctx)
	go uc.ConsumeDensity(ctx)
	go uc.ConsumeSpeedViolations(ctx)
	go uc.ConsumeAirQuality(ctx)

	log.Println("Analytics Consumer servisi başlatıldı. Kafka dinleniyor ve ClickHouse'a yazılıyor...")

	// Graceful Shutdown
	shutdownSig := make(chan os.Signal, 1)
	signal.Notify(shutdownSig, os.Interrupt, syscall.SIGTERM)

	<-shutdownSig
	log.Println("Analytics servisi kapatılıyor...")
}
