package usecase

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log"
	"os"
	"strings"
	"twinup/internal/repository"

	"github.com/golang-jwt/jwt/v5"
)

type GatekeeperUsecase interface {
	StartBridge(ctx context.Context) error
}

type gatekeeperUsecase struct {
	repo      repository.GatekeeperRepository
	publicKey *rsa.PublicKey
}

// Güvenli veri zarfı (Envelope) modeli
type SecurityEnvelope struct {
	Token string          `json:"token"`
	Data  json.RawMessage `json:"data"`
}

func NewGatekeeperUsecase(repo repository.GatekeeperRepository) GatekeeperUsecase {
	uc := &gatekeeperUsecase{repo: repo}
	uc.loadPublicKey()
	return uc
}

func NewGatekeeperUsecaseWithRepo(repo repository.GatekeeperRepository) GatekeeperUsecase {
	uc := &gatekeeperUsecase{repo: repo}
	uc.loadPublicKey()
	return uc
}

// Asimetrik Public Key'i yükleyen fonksiyon
func (u *gatekeeperUsecase) loadPublicKey() {
	pubPath := "certs/public.pem"
	pubBytes, err := os.ReadFile(pubPath)
	if err != nil {
		log.Printf("UYARI: Gatekeeper public.pem anahtarını bulamadı. Güvenlik doğrulaması başarısız olabilir! Hata: %v\n", err)
		return
	}

	block, _ := pem.Decode(pubBytes)
	if block == nil {
		log.Println("UYARI: Geçersiz public key formatı.")
		return
	}

	pubKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		log.Printf("UYARI: Public key ayrıştırılamadı: %v\n", err)
		return
	}

	u.publicKey = pubKey.(*rsa.PublicKey)
	log.Println("Gatekeeper: Asimetrik Public Key başarıyla yüklendi. Token doğrulaması aktif.")
}

func (u *gatekeeperUsecase) StartBridge(ctx context.Context) error {
	channels := []string{
		"city:traffic_lights",
		"city:density",
		"city:speed_violations",
		"city:air_quality",
	}

	pubsub := u.repo.SubscribeRedis(ctx, channels...)
	defer pubsub.Close()

	log.Println("Gatekeeper köprüsü kuruldu, Redis dinleniyor ve Güvenlik Filtresi devrede...")

	// Kanalları daha kararlı ve bloklanmayan ReceiveMessage yöntemi ile dinliyoruz
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Redis'ten yeni bir mesaj gelene kadar bekler, bağlantı anlık kopsa bile kilitlenmez
			msg, err := pubsub.ReceiveMessage(ctx)
			if err != nil {
				log.Printf("Redis'ten mesaj alınırken hata: %v. Yeniden deneniyor...\n", err)
				continue
			}

			// 1. Gelen payload'u güvenlik zarfına çöz
			var envelope SecurityEnvelope
			err = json.Unmarshal([]byte(msg.Payload), &envelope)
			if err != nil {
				log.Printf("Güvenlik Filtresi: Geçersiz zarf formatı. Mesaj reddedildi!\n")
				continue
			}

			// 2. Token doğrulaması yap ve yetkileri kontrol et
			if err := u.verifyTokenAndPermissions(envelope.Token); err != nil {
				log.Printf("Güvenlik Filtresi: Yetkisiz Giriş Girişimi! Mesaj engellendi: %v\n", err)
				continue
			}

			// 3. Her şey yolundaysa kanal adından topic adını türet
			kafkaTopic := strings.ReplaceAll(msg.Channel, ":", "_")

			// 4. Kafka'ya SADECE arındırılmış temiz sensör verisini (data) gönder
			err = u.repo.PublishToKafka(ctx, kafkaTopic, []byte(msg.Channel), envelope.Data)
			if err != nil {
				log.Printf("Kafka'ya yazarken hata oluştu (Topic: %s): %v\n", kafkaTopic, err)
				continue
			}

			log.Printf("Güvenlik Filtresi: [%s] verisi başarıyla doğrulandı ve Kafka'ya iletildi.\n", kafkaTopic)
		}
	}
}

// Token'ın imzasını ve 'write:system' yetkisini doğrulayan fonksiyon
func (u *gatekeeperUsecase) verifyTokenAndPermissions(tokenStr string) error {
	if u.publicKey == nil {
		return errors.New("public key yüklü değil")
	}

	// Token imzasını çöz
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("beklenmeyen imza yöntemi")
		}
		return u.publicKey, nil
	})

	if err != nil || !token.Valid {
		return errors.New("geçersiz veya süresi dolmuş token")
	}

	// Yetki (RBAC) kontrolü
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return errors.New("token claims okunamadı")
	}

	permissions, ok := claims["permissions"].([]interface{})
	if !ok {
		return errors.New("yetki listesi bulunamadı")
	}

	// 'write:system' yetkisi var mı diye bakıyoruz
	hasRequiredPermission := false
	for _, perm := range permissions {
		if perm.(string) == "write:system" {
			hasRequiredPermission = true
			break
		}
	}

	if !hasRequiredPermission {
		return errors.New("bu işlem için 'write:system' yetkisi eksik")
	}

	return nil
}
