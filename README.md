yüksek verimli mikroservis mimarisi üzerine kurulu; gerçek zamanlı veri akışı sağlayan ve AI destekli projeksiyonlar üreten bir platformdur.

Sistem;

- Redis üzerinden üretilen sensör verilerini toplar
- Apache Kafka ile güvenilir veri akışı sağlar
- ClickHouse üzerinde analitik sorgular çalıştırır
- Python AI servisi ile gelecek projeksiyonları üretir
- React + MapLibre ile gerçek zamanlı harita üzerinde görselleştirir.

Mimari Diyagramı:
- Fake Data Service (Go)
          │
          ▼
      Redis Pub/Sub
          │
          ▼
    Kafka Gatekeeper (Go)
          │
          ▼
        Kafka
          │
 ┌────────┴─────────┐
 ▼                  ▼
ClickHouse      AI Service (Python)
                     │
                     ▼
              React + MapLibre


Teknolojiler:

Go:	Backend mikroservisleri
Python:	AI projeksiyon servisi
React:	Frontend
Kafka:	Event Streaming
Redis:	Pub/Sub
ClickHouse:	Analitik
PostgreSQ:L	Auth
Docker:	Container
AWS:	Deployment

Donanım Gereksinimleri
İşletim Sistemi: Linux (Ubuntu 22.04+ önerilir), macOS veya Windows (WSL2 ile).
Bellek (RAM): * Lokal Geliştirme: En az 8 GB RAM (Tüm servisler ve Docker için).
Production (Sunucu): En az 4 GB RAM (Tüm servislerin aynı anda çalışması için).
Disk: Docker imajlarının derlenmesi ve veritabanı logları için en az 20 GB boş disk alanı.

2. Yazılım ve Araç Gereksinimleri
Docker Engine & Docker Compose: Servislerin konteynerize edilmesi ve orkestrasyonu için şarttır.
Go (Golang) 1.23+: Servislerin derlenmesi için gereklidir (Geliştirici bilgisayarlarında).
Python 3.10+: AI servisi için gereklidir.
Node.js 18+ & npm/yarn: Frontend (React) projesini derlemek için gereklidir.

Git: Versiyon kontrolü ve repo yönetimi için.
3. Altyapı ve Veri Gereksinimleri
Kafka: Veri akış yönetimi için (docker-compose üzerinde çalışır).
Redis: Cache (önbellek) mekanizması için.
PostgreSQL: İlişkisel verilerin tutulması için.

ClickHouse: Büyük ölçekli analitik verilerin depolanması için.
4. Güvenlik ve Kimlik Doğrulama
SSL/TLS Sertifikaları: Yerel testlerde self-signed (kendi oluşturduğun) sertifikalar 
Environment Variables (.env dosyası): Veritabanı şifreleri, API anahtarları ve JWT secret anahtarlarının güvenli bir şekilde saklanması için.

Kurulum
Repoyu klonlayın:**
git clone <repo>
cd twinup
docker compose up --build -d
docker compose ps

Ortam Değişkenleri:
Değişken Adı       Açıklama                              Varsayılan Değer
DB_HOST          PostgreSQL veritabanı adresi                postgres
DB_PORT          PostgreSQL port numarası                    5432
CLICKHOUSE_URL   ClickHouse veritabanı bağlantı adresi       http://clickhouse:8123
KAFKA_BROKER     Kafka mesaj kuyruğu adresi,                 kafka:9092
REDIS_ADDR       Redis sunucu adresi                         redis:6379
JWT_SECRET       Auth servisi için gizli anahtar             super-secret-key
AI_SERVICE_URL   AI Python servisi endpoint'i                http://ai_service:5000

Mikroservisler:
Servis Adı       Teknoloji                   Sorumluluk Alanı
Auth               Go                        "Kullanıcı kimlik doğrulama, JWT üretimi ve yetkilendirme."
Gatekeeper         Go                        "İsteklerin doğrulanması (Rate limiting, CORS, Routing) ve servisler arası geçit."
Analytics          Go                        "Veri toplama, işleme ve ClickHouse'a yüksek hızlı veri yazma."
Faker              Go                         Sistem testleri ve prototipleme için sahte (mock) veri üretimi.
AI Service       Python                      "AI model çıkarımı, veri projeksiyonu ve analitik hesaplamalar."
Frontend         React                       Kullanıcı dashboard'u ve veri görselleştirme arayüzü.

Servisler Arası İletişim Akışı
Giriş Noktası: Kullanıcı istekleri Gatekeeper üzerinden sisteme giriş yapar.
Yetkilendirme: Tüm istekler Auth servisi tarafından public.pem anahtarı ile doğrulanır.
Veri Akışı: Sistemde gerçekleşen olaylar Kafka topic'lerine yayınlanır.
Analiz: Analytics servisi Kafka'daki verileri tüketir ve ClickHouse veritabanına işler.
AI Modeli: AI Service, veritabanındaki verileri alarak periyodik projeksiyonlar üretir.

Mimari Prensipler:
Single Responsibility: Her servis sadece tek bir işi en iyi şekilde yapar.
Loose Coupling: Servisler birbirine doğrudan bağımlı değildir; Kafka üzerinden haberleşirler.
Scalability: Yoğun trafik alan bir servis (örneğin Analytics), diğerlerinden bağımsız olarak docker-compose ile çoğaltılabilir.

-API
TwinUp API, RESTful mimari prensiplerine uygun olarak geliştirilmiştir. Tüm istek ve yanıtlar JSON formatındadır ve standart HTTP durum kodları (200, 201, 400, 401, 403, 404, 500 vb.) kullanılmaktadır.
 Kimlik Doğrulama:
 API'ye erişmek için Authorization: Bearer <JWT_TOKEN> başlığı gereklidir. Token, /auth/login endpoint'inden alınır.
 API Endpointleri:
Method	Endpoint	                 Açıklama	                                                                              Erişim
POST	  /api/v1/auth/login	      Kullanıcı kimlik doğrulaması yapar ve JWT Access Token üretir.	                        Public
POST	  /api/v1/auth/refresh	    Mevcut Refresh Token kullanılarak yeni Access Token üretir.	                            Public
GET	    /api/v1/analytics/stats   ClickHouse üzerinde tutulan verilerden genel istatistikleri döndürür.                  	Protected
POST	  /api/v1/analytics/query	  Kullanıcının gönderdiği analitik sorguları çalıştırır ve sonuçlarını döndürür.        	Protected
GET	    /api/v1/ai/projection	    Python AI servisi tarafından üretilen gelecek projeksiyonlarını döndürür.	              Protected

Sorun Giderme (Troubleshooting)
 "No space left on device" Hatası
  Bu hata, Docker'ın derleme (build) sırasında kullandığı geçici diskin dolduğunu gösterir.
  docker system prune -af komutunu çalıştırarak tüm kullanılmayan imajları, konteynerleri ve cache'leri temizleyin.
