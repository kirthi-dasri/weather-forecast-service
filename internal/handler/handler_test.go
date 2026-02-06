package handler

import (
    "context"
    "encoding/json"
    "errors"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/weather-forecast-service/internal/domain"
    "github.com/weather-forecast-service/internal/service"
)

type mockWeatherService struct {
    forecast func(context.Context, float64, float64) (*domain.Weather, error)
}

func (m *mockWeatherService) GetForecast(ctx context.Context, lat, lon float64) (*domain.Weather, error) {
    if m.forecast != nil {
        return m.forecast(ctx, lat, lon)
    }
    return nil, errors.New("not implemented")
}

func TestNewWeatherHandler(t *testing.T) {
    _, err := NewWeatherHandler(&mockWeatherService{})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    _, err = NewWeatherHandler(nil)
    if err == nil {
        t.Fatal("expected error for nil service")
    }
}

func TestGetForecast(t *testing.T) {
    sunny, _ := domain.NewWeather("Sunny", 85, domain.Hot)

    tests := []struct {
        name       string
        method     string
        query      string
        mock       func(context.Context, float64, float64) (*domain.Weather, error)
        wantStatus int
        wantError  string
    }{
        {
            name:       "valid request",
            method:     http.MethodGet,
            query:      "?lat=40.7128&lon=-74.0060",
            mock:       func(_ context.Context, _, _ float64) (*domain.Weather, error) { return sunny, nil },
            wantStatus: http.StatusOK,
        },
        {
            name:       "missing lat",
            method:     http.MethodGet,
            query:      "?lon=-74.0060",
            wantStatus: http.StatusBadRequest,
            wantError:  "missing required parameter: lat",
        },
        {
            name:       "missing lon",
            method:     http.MethodGet,
            query:      "?lat=40.7128",
            wantStatus: http.StatusBadRequest,
            wantError:  "missing required parameter: lon",
        },
        {
            name:       "invalid lat",
            method:     http.MethodGet,
            query:      "?lat=abc&lon=-74.0060",
            wantStatus: http.StatusBadRequest,
            wantError:  "invalid latitude: must be a number",
        },
        {
            name:       "invalid lon",
            method:     http.MethodGet,
            query:      "?lat=40.7128&lon=xyz",
            wantStatus: http.StatusBadRequest,
            wantError:  "invalid longitude: must be a number",
        },
        {
            name:   "lat out of range",
            method: http.MethodGet,
            query:  "?lat=91&lon=0",
            mock: func(_ context.Context, _, _ float64) (*domain.Weather, error) {
                return nil, domain.ErrInvalidLatitude
            },
            wantStatus: http.StatusBadRequest,
            wantError:  "invalid latitude: must be between -90 and 90",
        },
        {
            name:   "lon out of range",
            method: http.MethodGet,
            query:  "?lat=0&lon=181",
            mock: func(_ context.Context, _, _ float64) (*domain.Weather, error) {
                return nil, domain.ErrInvalidLongitude
            },
            wantStatus: http.StatusBadRequest,
            wantError:  "invalid longitude: must be between -180 and 180",
        },
        {
            name:   "service error",
            method: http.MethodGet,
            query:  "?lat=40.7128&lon=-74.0060",
            mock: func(_ context.Context, _, _ float64) (*domain.Weather, error) {
                return nil, errors.New("nws api down")
            },
            wantStatus: http.StatusInternalServerError,
            wantError:  "failed to get forecast: nws api down",
        },
        {
            name:       "wrong method",
            method:     http.MethodPost,
            query:      "?lat=40.7128&lon=-74.0060",
            wantStatus: http.StatusMethodNotAllowed,
            wantError:  "method not allowed",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            svc := &mockWeatherService{forecast: tt.mock}
            h, _ := NewWeatherHandler(svc)

            req := httptest.NewRequest(tt.method, "/forecast"+tt.query, nil)
            w := httptest.NewRecorder()

            h.GetForecast(w, req)

            if w.Code != tt.wantStatus {
                t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
            }

            if tt.wantError != "" {
                var resp ErrorResponse
                json.NewDecoder(w.Body).Decode(&resp)
                if resp.Error != tt.wantError {
                    t.Errorf("error = %q, want %q", resp.Error, tt.wantError)
                }
            }

            if tt.wantStatus == http.StatusOK {
                var resp ForecastResponse
                json.NewDecoder(w.Body).Decode(&resp)
                if resp.ShortForecast == "" {
                    t.Error("expected non-empty forecast")
                }
            }
        })
    }
}