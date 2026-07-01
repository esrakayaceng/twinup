package usecase

import (
	"context"
	"encoding/json"
	"log"
	"twinup/internal/repository"
)

type AnalyticsUsecase interface {
	ConsumeTrafficLights(ctx context.Context)
	ConsumeDensity(ctx context.Context)
	ConsumeSpeedViolations(ctx context.Context)
	ConsumeAirQuality(ctx context.Context)
}

type analyticsUsecase struct {
	repo repository.AnalyticsRepository
}

func NewAnalyticsUsecase(repo repository.AnalyticsRepository) AnalyticsUsecase {
	return &analyticsUsecase{repo: repo}
}

// Faker servisindeki struct modelleriyle eşleşen lokal tipler
type Location struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type TrafficLightModel struct {
	LampID           string   `json:"lamp_id"`
	Status           string   `json:"status"`
	TimingRemains    int      `json:"timing_remains"`
	IsMalfunctioning bool     `json:"is_malfunctioning"`
	IntersectionID   string   `json:"intersection_id"`
	Location         Location `json:"location"`
}

type DensityModel struct {
	ZoneID          string   `json:"zone_id"`
	VehicleCount    int      `json:"vehicle_count"`
	PedestrianCount int      `json:"pedestrian_count"`
	AvgSpeed        float64  `json:"avg_speed"`
	Location        Location `json:"location"`
	Timestamp       string   `json:"timestamp"`
}

type SpeedViolationModel struct {
	VehicleID string   `json:"vehicle_id"`
	Speed     int      `json:"speed"`
	Limit     int      `json:"limit"`
	LaneID    int      `json:"lane_id"`
	Direction string   `json:"direction"`
	Location  Location `json:"location"`
}

type AirQualityModel struct {
	SensorID  string   `json:"sensor_id"`
	Co2       int      `json:"co2"`
	No2       int      `json:"no2"`
	AqiScore  int      `json:"aqi_score"`
	Humidity  int      `json:"humidity"`
	Temp      float64  `json:"temp"`
	WindSpeed float64  `json:"wind_speed"`
	Location  Location `json:"location"`
}

func (u *analyticsUsecase) ConsumeTrafficLights(ctx context.Context) {
	reader := u.repo.GetKafkaReader("city_traffic_lights", "analytics-group")
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Traffic Lights Kafka okuma hatası: %v", err)
			return
		}

		var m TrafficLightModel
		if err := json.Unmarshal(msg.Value, &m); err == nil {
			_ = u.repo.InsertTrafficLight(ctx, m.LampID, m.Status, m.TimingRemains, m.IsMalfunctioning, m.IntersectionID, m.Location.Lat, m.Location.Lng)
		}
	}
}

func (u *analyticsUsecase) ConsumeDensity(ctx context.Context) {
	reader := u.repo.GetKafkaReader("city_density", "analytics-group")
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Density Kafka okuma hatası: %v", err)
			return
		}

		var m DensityModel
		if err := json.Unmarshal(msg.Value, &m); err == nil {
			_ = u.repo.InsertDensity(ctx, m.ZoneID, m.VehicleCount, m.PedestrianCount, m.AvgSpeed, m.Location.Lat, m.Location.Lng, m.Timestamp)
		}
	}
}

func (u *analyticsUsecase) ConsumeSpeedViolations(ctx context.Context) {
	reader := u.repo.GetKafkaReader("city_speed_violations", "analytics-group")
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Speed Violations Kafka okuma hatası: %v", err)
			return
		}

		var m SpeedViolationModel
		if err := json.Unmarshal(msg.Value, &m); err == nil {
			_ = u.repo.InsertSpeedViolation(ctx, m.VehicleID, m.Speed, m.Limit, m.LaneID, m.Direction, m.Location.Lat, m.Location.Lng)
		}
	}
}

func (u *analyticsUsecase) ConsumeAirQuality(ctx context.Context) {
	reader := u.repo.GetKafkaReader("city_air_quality", "analytics-group")
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Air Quality Kafka okuma hatası: %v", err)
			return
		}

		var m AirQualityModel
		if err := json.Unmarshal(msg.Value, &m); err == nil {
			_ = u.repo.InsertAirQuality(ctx, m.SensorID, m.Co2, m.No2, m.AqiScore, m.Humidity, m.Temp, m.WindSpeed, m.Location.Lat, m.Location.Lng)
		}
	}
}
