package service

import (
    "context"
    "fmt"

    "github.com/weather-forecast-service/internal/domain"
    "github.com/weather-forecast-service/internal/repository"
)

type WeatherService interface {
    GetForecast(ctx context.Context, lat, lon float64) (*domain.Weather, error)
}

type weatherService struct {
    client *repository.NWSClient
}

func NewWeatherService(client *repository.NWSClient) (WeatherService, error) {
    if client == nil {
        return nil, fmt.Errorf("client cannot be nil")
    }
    return &weatherService{client: client}, nil
}

func (s *weatherService) GetForecast(ctx context.Context, lat, lon float64) (*domain.Weather, error) {
    coords, err := domain.NewCoordinates(lat, lon)
    if err != nil {
        return nil, err
    }
    return s.client.GetForecast(ctx, coords)
}