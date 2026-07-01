package repository

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type GatekeeperRepository interface {
	SubscribeRedis(ctx context.Context, channels ...string) *redis.PubSub
	PublishToKafka(ctx context.Context, topic string, key []byte, value []byte) error
	CreateTopics(ctx context.Context, topics []string) error
	Close() error
}

type gatekeeperRepo struct {
	redisClient *redis.Client
	kafkaWriter *kafka.Writer
	kafkaAddr   string
}

func NewGatekeeperRepository(redisAddr string, kafkaAddr string) GatekeeperRepository {
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	kw := &kafka.Writer{
		Addr:     kafka.TCP(kafkaAddr),
		Balancer: &kafka.LeastBytes{},
	}

	return &gatekeeperRepo{
		redisClient: rdb,
		kafkaWriter: kw,
		kafkaAddr:   kafkaAddr,
	}
}

func (r *gatekeeperRepo) SubscribeRedis(ctx context.Context, channels ...string) *redis.PubSub {
	return r.redisClient.Subscribe(ctx, channels...)
}

func (r *gatekeeperRepo) PublishToKafka(ctx context.Context, topic string, key []byte, value []byte) error {
	return r.kafkaWriter.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   key,
		Value: value,
	})
}

// Yeni ve Güvenli CreateTopics Metodu
func (r *gatekeeperRepo) CreateTopics(ctx context.Context, topics []string) error {
	// Doğrudan broker'a genel bir bağlantı açıyoruz (Lider seçimi yapmadan)
	conn, err := kafka.Dial("tcp", r.kafkaAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	var kafkaTopics []kafka.TopicConfig
	for _, t := range topics {
		kafkaTopics = append(kafkaTopics, kafka.TopicConfig{
			Topic:             t,
			NumPartitions:     1,
			ReplicationFactor: 1,
		})
	}

	// Broker üzerinden toplu oluşturma isteği gönderiyoruz
	err = conn.CreateTopics(kafkaTopics...)
	if err != nil {
		return err
	}

	log.Println("Gerekli tüm Kafka topic'leri kontrol edildi ve hazır hale getirildi.")
	return nil
}

func (r *gatekeeperRepo) Close() error {
	if err := r.redisClient.Close(); err != nil {
		return err
	}
	return r.kafkaWriter.Close()
}
