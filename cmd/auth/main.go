package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var privateKey *rsa.PrivateKey

// DB bağlantısı
var db *sql.DB

// Kullanıcı Modeli
type User struct {
	ID       int
	Username string
	Password string
	Role     string
}

// Login İstek Modeli
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func main() {
	// 1. JWT Sertifikalarını Hazırla
	err := initKeys()
	if err != nil {
		log.Fatalf("Sertifika anahtarları hazırlanamadı: %v", err)
	}

	// 2. PostgreSQL Bağlantısını Kur
	connStr := "host=localhost port=5432 user=twinup_admin password=postgres_secret dbname=twinup_auth sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Veritabanı sürücüsü başlatılamadı: %v", err)
	}
	defer db.Close()

	// Bağlantıyı test et
	if err := db.Ping(); err != nil {
		log.Fatalf("PostgreSQL'e bağlanılamadı: %v", err)
	}
	fmt.Println("PostgreSQL Auth veritabanına başarıyla bağlanıldı.")

	// 3. Tabloları ve Örnek Veriyi Hazırla (Migration)
	initDatabase()

	// 4. API Sunucusunu Başlat
	r := gin.Default()

	r.POST("/api/auth/login", loginHandler)

	fmt.Println("Auth API Sunucusu 8080 portunda başlatılıyor...")
	r.Run(":8080")
}

func initDatabase() {
	// Kullanıcılar tablosunu oluştur
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		role VARCHAR(30) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("Tablo oluşturulamadı: %v", err)
	}

	// Eğer hiç kullanıcı yoksa örnek admin hesabı ekle
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		log.Fatalf("Kullanıcı sayısı sorgulanamadı: %v", err)
	}

	if count == 0 {
		// Şifreyi hash'le: twinup42
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("twinup42"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("Şifre hash'lenemedi: %v", err)
		}

		insertQuery := `INSERT INTO users (username, password, role) VALUES ($1, $2, $3)`
		_, err = db.Exec(insertQuery, "admin", string(hashedPassword), "administrator")
		if err != nil {
			log.Fatalf("Örnek kullanıcı eklenemedi: %v", err)
		}
		fmt.Println("--> Veritabanında kullanıcı bulunamadı. İlk 'admin' hesabı güvenli bir şekilde oluşturuldu (Şifre: twinup42).")
	}
}

func loginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz istek formatı"})
		return
	}

	// Veritabanından kullanıcıyı sorgula
	var user User
	query := "SELECT id, username, password, role FROM users WHERE username = $1"
	err := db.QueryRow(query, req.Username).Scan(&user.ID, &user.Username, &user.Password, &user.Role)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Hatalı kullanıcı adı veya şifre"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Veritabanı hatası"})
		return
	}

	// Şifre doğrulama (Hash kontrolü)
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Hatalı kullanıcı adı veya şifre"})
		return
	}

	// Yetkileri rol bazlı belirle
	permissions := []string{"read:analytics"}
	if user.Role == "administrator" {
		permissions = append(permissions, "write:system", "delete:records")
	}

	// JWT RS256 Token Üretimi
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub":         user.Username,
		"role":        user.Role,
		"permissions": permissions,
		"exp":         time.Now().Add(time.Hour * 24).Unix(),
		"iat":         time.Now().Unix(),
	})

	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token üretilemedi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": tokenString,
		"token_type":   "Bearer",
		"expires_in":   86400,
		"role":         user.Role,
		"permissions":  permissions,
	})
}

func initKeys() error {
	certDir := "certs"
	privPath := filepath.Join(certDir, "private.pem")
	pubPath := filepath.Join(certDir, "public.pem")

	if _, err := os.Stat(privPath); err == nil {
		privBytes, err := os.ReadFile(privPath)
		if err != nil {
			return err
		}
		block, _ := pem.Decode(privBytes)
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		return err
	}

	err := os.MkdirAll(certDir, 0755)
	if err != nil {
		return err
	}

	reader := rand.Reader
	bitSize := 2048
	key, err := rsa.GenerateKey(reader, bitSize)
	if err != nil {
		return err
	}
	privateKey = key

	privFile, err := os.OpenFile(privPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer privFile.Close()

	var privBlock = &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}
	err = pem.Encode(privFile, privBlock)
	if err != nil {
		return err
	}

	pubFile, err := os.OpenFile(pubPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer pubFile.Close()

	asn1Bytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return err
	}
	var pubBlock = &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: asn1Bytes,
	}
	err = pem.Encode(pubFile, pubBlock)
	return err
}
