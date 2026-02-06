package handler

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"

    "github.com/weather-forecast-service/internal/domain"
    "github.com/weather-forecast-service/internal/service"
)

type WeatherHandler struct {
    service service.WeatherService
}

func NewWeatherHandler(svc service.WeatherService) (*WeatherHandler, error) {
    if svc == nil {
        return nil, fmt.Errorf("service cannot be nil")
    }
    return &WeatherHandler{service: svc}, nil
}

type ForecastResponse struct {
    ShortForecast string  `json:"shortForecast"`
    Temperature   float64 `json:"temperature"`
    Category      string  `json:"temperatureCategory"`
}

type ErrorResponse struct {
    Error string `json:"error"`
}

func (h *WeatherHandler) GetForecast(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        h.writeError(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
    defer cancel()

    latStr := r.URL.Query().Get("lat")
    lonStr := r.URL.Query().Get("lon")

    if latStr == "" {
        h.writeError(w, "missing required parameter: lat", http.StatusBadRequest)
        return
    }
    if lonStr == "" {
        h.writeError(w, "missing required parameter: lon", http.StatusBadRequest)
        return
    }

    lat, err := strconv.ParseFloat(latStr, 64)
    if err != nil {
        h.writeError(w, "invalid latitude: must be a number", http.StatusBadRequest)
        return
    }

    lon, err := strconv.ParseFloat(lonStr, 64)
    if err != nil {
        h.writeError(w, "invalid longitude: must be a number", http.StatusBadRequest)
        return
    }

    weather, err := h.service.GetForecast(ctx, lat, lon)
    if err != nil {
        switch {
        case errors.Is(err, domain.ErrInvalidLatitude):
            h.writeError(w, "invalid latitude: must be between -90 and 90", http.StatusBadRequest)
        case errors.Is(err, domain.ErrInvalidLongitude):
            h.writeError(w, "invalid longitude: must be between -180 and 180", http.StatusBadRequest)
        case ctx.Err() != nil:
            h.writeError(w, "request timeout", http.StatusGatewayTimeout)
        default:
            log.Printf("forecast error: %v", err)
            h.writeError(w, fmt.Sprintf("failed to get forecast: %s", err.Error()), http.StatusInternalServerError)
        }
        return
    }

    h.writeJSON(w, ForecastResponse{
        ShortForecast: weather.ShortForecast,
        Temperature:   weather.Temperature,
        Category:      weather.Category.String(),
    }, http.StatusOK)
}

func (h *WeatherHandler) RegisterRoutes(mux *http.ServeMux) {
    mux.HandleFunc("/forecast", h.GetForecast)
}

func (h *WeatherHandler) writeJSON(w http.ResponseWriter, data interface{}, status int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func (h *WeatherHandler) writeError(w http.ResponseWriter, msg string, status int) {
    h.writeJSON(w, ErrorResponse{Error: msg}, status)
}