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

	// 1. Repository katmanını ayağa kaldır
	repo := repository.NewGatekeeperRepository("localhost:6379", "localhost:9092")
	defer func() {
		if err := repo.Close(); err != nil {
			log.Printf("Bağlantılar kapatılırken hata: %v\n", err)
		}
	}()

	// 2. Köprü başlamadan önce gerekli tüm kuyrukları (topic) garanti altına alıyoruz
	requiredTopics := []string{
		"city_traffic_lights",
		"city_density",
		"city_speed_violations",
		"city_air_quality",
	}
	if err := repo.CreateTopics(ctx, requiredTopics); err != nil {
		log.Fatalf("Kafka topic'leri oluşturulurken kritik hata: %v", err)
	}

	// 3. İş mantığı katmanını ayağa kaldır ve repository'i enjekte et
	uc := usecase.NewGatekeeperUsecaseWithRepo(repo)

	// 4. Köprüyü ayrı bir iş parçacığında (Goroutine) başlat
	go func() {
		if err := uc.StartBridge(ctx); err != nil {
			log.Fatalf("Gatekeeper çalışırken kritik hata: %v", err)
		}
	}()

	// Graceful Shutdown
	shutdownSig := make(chan os.Signal, 1)
	signal.Notify(shutdownSig, os.Interrupt, syscall.SIGTERM)

	log.Println("Gatekeeper başarıyla başlatıldı. Durdurmak için Ctrl+C tuşlarına basın.")
	<-shutdownSig
	log.Println("Gatekeeper kapatılıyor...")
}
