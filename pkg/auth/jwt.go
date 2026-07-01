package auth

import (
	"crypto/rsa"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

type UserClaims struct {
	Username    string   `json:"username"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"` // Görev belgesindeki yetki tabanlı yönetim için
	jwt.RegisteredClaims
}

func NewJWTManager() (*JWTManager, error) {
	// Anahtarlar yoksa üretilsin
	if err := GenerateRSAKeysIfNotExist(); err != nil {
		return nil, err
	}

	// Private Key Oku
	privBytes, err := os.ReadFile(filepath.Join("certs", "private.pem"))
	if err != nil {
		return nil, err
	}
	privKey, err := jwt.ParseRSAPrivateKeyFromPEM(privBytes)
	if err != nil {
		return nil, err
	}

	// Public Key Oku
	pubBytes, err := os.ReadFile(filepath.Join("certs", "public.pem"))
	if err != nil {
		return nil, err
	}
	pubKey, err := jwt.ParseRSAPublicKeyFromPEM(pubBytes)
	if err != nil {
		return nil, err
	}

	return &JWTManager{privateKey: privKey, publicKey: pubKey}, nil
}

// GenerateToken asimetrik şifreleme (RS256) ile token üretir
func (m *JWTManager) GenerateToken(username string, role string, permissions []string) (string, error) {
	claims := UserClaims{
		Username:    username,
		Role:        role,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)), // 24 saat geçerli
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// RS256 algoritmik standardı asimetrik şifrelemeyi ifade eder
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(m.privateKey)
}

// VerifyToken public key kullanarak token'ın doğruluğunu onaylar
func (m *JWTManager) VerifyToken(tokenStr string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("beklenmeyen şifreleme metodu: %v", token.Header["alg"])
		}
		return m.publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("geçersiz token")
}
