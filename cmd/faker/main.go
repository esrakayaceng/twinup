package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// Auth servisinden dönecek yanıt modeli
type LoginResponse struct {
	AccessToken string `json:"access_token"`
}

// Gatekeeper'ın beklediği Güvenlik Zarfı (Envelope)
type SecurityEnvelope struct {
	Token string      `json:"token"`
	Data  interface{} `json:"data"`
}

var ctx = context.Background()

func main() {
	// 1. Redis Bağlantısını Kur
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()

	// 2. Auth Servisinden Token Al
	token, err := fetchToken()
	if err != nil {
		log.Fatalf("Faker başlatılamadı, Auth servisinden token alınamadı: %v", err)
	}
	log.Println("Faker: Auth servisinden güvenli JWT Token başarıyla alındı.")

	log.Println("Faker: Akıllı şehir sensör verileri üretilmeye başlanıyor...")
	ticker := time.NewTicker(2 * time.Second) // 2 saniyede bir veri üretecek
	defer ticker.Stop()

	for range ticker.C {
		// Rastgele bir kanal seç ve veri üret
		channel, data := generateMockData()

		// Veriyi güvenlik zarfına koy
		envelope := SecurityEnvelope{
			Token: token,
			Data:  data,
		}

		// JSON formatına dönüştür
		payload, err := json.Marshal(envelope)
		if err != nil {
			log.Printf("Veri serialize edilemedi: %v\n", err)
			continue
		}

		// Redis'e bas
		err = rdb.Publish(ctx, channel, payload).Err()
		if err != nil {
			log.Printf("Redis'e veri gönderilirken hata: %v\n", err)
		} else {
			log.Printf("[%s] kanalına güvenli veri zarfı gönderildi.\n", channel)
		}
	}
}

// Auth servisinden dinamik token alan fonksiyon
func fetchToken() (string, error) {
	url := "http://localhost:8080/api/auth/login"
	loginData := map[string]string{
		"username": "admin",
		"password": "twinup42",
	}
	jsonData, _ := json.Marshal(loginData)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("auth servisi hata kodu döndürdü: %d", resp.StatusCode)
	}

	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return "", err
	}

	return loginResp.AccessToken, nil
}

// Dokümandaki TwinUp Akıllı Şehir veri tiplerini simüle eden fonksiyon
func generateMockData() (string, map[string]interface{}) {
	channels := []string{"city:traffic_lights", "city:density", "city:speed_violations", "city:air_quality"}
	selectedChannel := channels[rand.Intn(len(channels))]

	data := make(map[string]interface{})
	data["timestamp"] = time.Now().Format(time.RFC3339)
	data["region"] = fmt.Sprintf("Region-%d", rand.Intn(5)+1)

	switch selectedChannel {
	case "city:traffic_lights":
		data["junction_id"] = rand.Intn(100)
		data["status"] = []string{"RED", "GREEN", "YELLOW"}[rand.Intn(3)]
	case "city:density":
		data["vehicle_count"] = rand.Intn(150)
		data["congestion_percentage"] = rand.Intn(100)
	case "city:speed_violations":
		data["plate"] = fmt.Sprintf("42TS%d", rand.Intn(9000)+1000)
		data["speed"] = rand.Intn(60) + 100 // 100 - 160 arası hız
	case "city:air_quality":
		data["aqi"] = rand.Intn(200) // Air Quality Index
		data["pm25"] = rand.Float64() * 50
	}

	return selectedChannel, data
}
