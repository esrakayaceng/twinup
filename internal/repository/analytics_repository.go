package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/segmentio/kafka-go"
)

// Interface tanımı
type AnalyticsRepository interface {
	GetKafkaReader(topic string, groupID string) *kafka.Reader
	InsertTrafficLight(ctx context.Context, lampID string, status string, timing int, isMal bool, intID string, lat float64, lng float64) error
	InsertDensity(ctx context.Context, zoneID string, vCount int, pCount int, avgSpeed float64, lat float64, lng float64, timestamp string) error
	InsertSpeedViolation(ctx context.Context, vID string, speed int, limit int, laneID int, dir string, lat float64, lng float64) error
	InsertAirQuality(ctx context.Context, sID string, co2 int, no2 int, aqi int, hum int, temp float64, wind float64, lat float64, lng float64) error
	Close() error
}

// Struct tanımı
type analyticsRepo struct {
	chConn    clickhouse.Conn
	kafkaAddr string
}

// Constructor fonksiyonu
func NewAnalyticsRepository(chAddr string, chUser string, chPass string, kafkaAddr string) (AnalyticsRepository, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{chAddr},
		Auth: clickhouse.Auth{
			Database: "default",
			Username: chUser,
			Password: chPass,
		},
		DialTimeout: time.Second * 30,
	})
	if err != nil {
		return nil, fmt.Errorf("clickhouse bağlantı hatası: %w", err)
	}

	// Interface kurallarına tam uyduğu için artık burada kırmızı çizgi yanmayacaktır
	return &analyticsRepo{
		chConn:    conn,
		kafkaAddr: kafkaAddr,
	}, nil
}

func (r *analyticsRepo) GetKafkaReader(topic string, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{r.kafkaAddr},
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
}

func (r *analyticsRepo) InsertTrafficLight(ctx context.Context, lampID string, status string, timing int, isMal bool, intID string, lat float64, lng float64) error {
	var malVal uint8 = 0
	if isMal {
		malVal = 1
	}
	query := `INSERT INTO traffic_lights (lamp_id, status, timing_remains, is_malfunctioning, intersection_id, lat, lng) VALUES (?, ?, ?, ?, ?, ?, ?)`
	return r.chConn.Exec(ctx, query, lampID, status, timing, malVal, intID, lat, lng)
}

func (r *analyticsRepo) InsertDensity(ctx context.Context, zoneID string, vCount int, pCount int, avgSpeed float64, lat float64, lng float64, timestamp string) error {
	query := `INSERT INTO density (zone_id, vehicle_count, pedestrian_count, avg_speed, lat, lng, timestamp) VALUES (?, ?, ?, ?, ?, ?, ?)`
	return r.chConn.Exec(ctx, query, zoneID, vCount, pCount, avgSpeed, lat, lng, timestamp)
}

func (r *analyticsRepo) InsertSpeedViolation(ctx context.Context, vID string, speed int, limit int, laneID int, dir string, lat float64, lng float64) error {
	query := `INSERT INTO speed_violations (vehicle_id, speed, limit_val, lane_id, direction, lat, lng) VALUES (?, ?, ?, ?, ?, ?, ?)`
	return r.chConn.Exec(ctx, query, vID, speed, limit, laneID, dir, lat, lng)
}

func (r *analyticsRepo) InsertAirQuality(ctx context.Context, sID string, co2 int, no2 int, aqi int, hum int, temp float64, wind float64, lat float64, lng float64) error {
	query := `INSERT INTO air_quality (sensor_id, co2, no2, aqi_score, humidity, temp, wind_speed, lat, lng) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	return r.chConn.Exec(ctx, query, sID, co2, no2, aqi, hum, temp, wind, lat, lng)
}

func (r *analyticsRepo) Close() error {
	return r.chConn.Close()
}
