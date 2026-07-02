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

Go:	Backend mikroservisleri (Auth, Gatekeeper, Analytics, Faker)
Python:	AI projeksiyon servisi
React:	Frontend
Kafka:	KRaft modunda çalışan, veri kaybını önleyen kalıcı Event Streaming katmanı.
Redis:	IoT cihaz verilerinin ilk toplandığı Pub/Sub katmanı
ClickHouse: Analitik
PostgreSQL: Auth
Docker & Docker Compose: Container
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

-- RS256 JWT üretebilmesi için certs/ klasörü altında asimetrik anahtar çiftini oluştur
mkdir certs
openssl genpkey -algorithm RSA -out certs/private.pem -pkeyopt rsa_keygen_bits:2048
openssl rsa -pubout -in certs/private.pem -out certs/public.pem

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


-Bağımlılıklar
Go tabanlı servislerde (Auth, Gatekeeper, Analytics, Faker) kullanılan ana kütüphaneler:
*github.com/gin-gonic/ gin: Gatekeeper ve Auth servislerinin HTTP API yönlendirmelerini (routing) ve ara katman (middleware) yönetimini yüksek performansla     işletmek için kullanılmıştır.
*github.com/segmentio/kafka-go: Analytics servisinin Kafka topic'lerinden (partitions: 3) paralel goroutine'ler ile veri tüketmesini (consume) ve Gatekeeper'ın veri basmasını (produce) sağlayan, context uyumlu Kafka sürücüsüdür.

*github.com/ClickHouse/clickhouse-go/v2: Analytics servisinin, tüketilen telemetri verilerini ClickHouse veritabanına yüksek hızlı ve toplu (Batch Insert) şekilde yazması için kullanılan resmi yerel (native) sürücüdür.

*gorm.io/gorm & gorm.io/driver/postgres: Auth servisinin PostgreSQL ile konuşmasını sağlayan, kullanıcı ve Permission-based RBAC tablolarını yöneten ORM katmanıdır.

*github.com/golang-jwt/jwt/v5:  Asimetrik RS256 (Private/Public Key) algoritması ile token üretimi, claims zenginleştirmesi ve middleware üzerinde token doğrulaması için kullanılmıştır.

*crypto/bcrypt: Kullanıcı şifrelerinin PostgreSQL veritabanına kaydedilmeden önce kriptografik olarak güvenli bir şekilde hash'lenmesini sağlar.


Python uapay zeka servisi bağımlılıkları (ai_service) bağımlılıkları şu şekildedir:
*fastapi & uvicorn: AI modelinin tahmin sonuçlarını frontend ve diğer servislere asenkron olarak sunan yüksek performanslı API katmanıdır.
*clickhouse-connect: ClickHouse veritabanından ham yoğunluk verilerini yüksek hızda çekip doğrudan veri işleme katmanına aktaran resmi HTTP istemcisidir.
*pandas: Veritabanından çekilen zaman serisi verilerini yapılandırmak, timestamp bazlı manipülasyonlar yapmak ve matris formuna getirmek için kullanılan veri analizi kütüphanesidir.
*numpy
*scikit-learn

-Mimari Kararlar 
IoT sensör simülatöründen (Faker) çıkan ham veriler ilk olarak Redis Pub/Sub katmanına basılır. Buradan Gatekeeper vasıtasıyla doğrulanarak Apache Kafka kuyruğuna aktarılır.

Kullanıcı şifreleri ve yetkileri (Auth) için PostgreSQL,  Zaman serisi kentsel telemetri verilerinin saklanması ve işlenmesi için ClickHouse kullanıldı.

Servisler arası ve kullanıcı bazlı yetkilendirmede yerine asimetrik şifreleme algoritması (RS256 Private/Public Key) seçilmiştir.

5 ve 10 yıllık gelecek projeksiyonları için Python'da  Linear Regression kullanıldı.

-Sorun Giderme 
 "No space left on device" Hatası
  Bu hata, Docker'ın derleme (build) sırasında kullandığı geçici diskin dolduğunu gösterir.
  docker system prune -af komutunu çalıştırarak tüm kullanılmayan imajları, konteynerleri ve cache'leri temizleyin.
