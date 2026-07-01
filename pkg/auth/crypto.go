package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
)

// GenerateRSAKeysIfNotExist certs klasörü altında private ve public key çiftini oluşturur
func GenerateRSAKeysIfNotExist() error {
	privPath := filepath.Join("certs", "private.pem")
	pubPath := filepath.Join("certs", "public.pem")

	// Eğer anahtarlar zaten varsa tekrar üretme
	if _, err := os.Stat(privPath); err == nil {
		return nil
	}

	// Klasörü oluştur
	_ = os.MkdirAll("certs", os.ModePerm)

	// 2048 bitlik RSA anahtar çifti üretiliyor
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	// 1. Private Key'i Dosyaya Yazma
	privFile, err := os.Create(privPath)
	if err != nil {
		return err
	}
	defer privFile.Close()

	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	err = pem.Encode(privFile, &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privBytes,
	})
	if err != nil {
		return err
	}

	// 2. Public Key'i Dosyaya Yazma
	pubFile, err := os.Create(pubPath)
	if err != nil {
		return err
	}
	defer pubFile.Close()

	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return err
	}
	err = pem.Encode(pubFile, &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})
	return err
}
