# --- Aşama 1: Derleme (Build Stage) ---
FROM golang:1.22-alpine AS builder

# Gerekli sistem paketlerini kuruyoruz
RUN apk add --no-cache git gcc musl-dev

WORKDIR /app

# Bağımlılıkları önbelleğe almak için go.mod ve go.sum dosyalarını kopyalıyoruz
COPY go.mod go.sum ./
RUN go mod download

# Tüm kaynak kodları kopyalıyoruz
COPY . .

# Uygulamayı optimize ve statik olarak derliyoruz (CGO bağımlılığını kapatarak)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main .

# --- Aşama 2: Çalıştırma (Production Stage) ---
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Sadece derlenen binary dosyasını ilk aşamadan kopyalıyoruz
COPY --from=builder /app/main .
# Varsa config veya .env dosyalarını kopyalayabilirsin
# COPY --from=builder /app/.env . 

# Go servisinin çalışacağı port (Örn: 8080)
EXPOSE 8080

CMD ["./main"]