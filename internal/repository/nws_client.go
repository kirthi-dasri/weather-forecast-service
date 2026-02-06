package repository

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"

    "github.com/weather-forecast-service/internal/domain"
)

const (
    DefaultHTTPTimeout = 30 * time.Second
    UserAgent          = "weather-forecast-service/1.0"
)

type NWSClient struct {
    baseURL    string
    httpClient *http.Client
}

type nwsPointsResponse struct {
    Properties struct {
        Forecast string `json:"forecast"`
    } `json:"properties"`
}

type nwsForecastPeriod struct {
    Name          string  `json:"name"`
    ShortForecast string  `json:"shortForecast"`
    Temperature   float64 `json:"temperature"`
}

type nwsForecastResponse struct {
    Properties struct {
        Periods []nwsForecastPeriod `json:"periods"`
    } `json:"properties"`
}

func NewNWSClient(baseURL string, httpTimeout time.Duration) (*NWSClient, error) {
    if baseURL == "" {
        return nil, fmt.Errorf("base URL cannot be empty")
    }

    timeout := httpTimeout
    if timeout <= 0 {
        timeout = DefaultHTTPTimeout
    }

    return &NWSClient{
        baseURL: baseURL,
        httpClient: &http.Client{
            Timeout: timeout,
        },
    }, nil
}

func (c *NWSClient) GetForecast(ctx context.Context, coords *domain.Coordinates) (*domain.Weather, error) {
    if coords == nil {
        return nil, fmt.Errorf("coordinates cannot be nil")
    }

    pointsURL := fmt.Sprintf("%s/points/%s", c.baseURL, coords.String())

    var points nwsPointsResponse
    if err := c.getJSON(ctx, pointsURL, &points); err != nil {
        return nil, fmt.Errorf("points request failed: %w", err)
    }

    if points.Properties.Forecast == "" {
        return nil, fmt.Errorf("forecast URL not found in points response")
    }

    var forecast nwsForecastResponse
    if err := c.getJSON(ctx, points.Properties.Forecast, &forecast); err != nil {
        return nil, fmt.Errorf("forecast request failed: %w", err)
    }

    if len(forecast.Properties.Periods) == 0 {
        return nil, fmt.Errorf("no forecast periods available")
    }

    period := c.findTodayPeriod(forecast.Properties.Periods)
    if period.ShortForecast == "" {
        return nil, fmt.Errorf("empty forecast for period: %s", period.Name)
    }

    category := domain.CategorizeTemperature(period.Temperature)
    return domain.NewWeather(period.ShortForecast, period.Temperature, category)
}

func (c *NWSClient) findTodayPeriod(periods []nwsForecastPeriod) nwsForecastPeriod {
    for _, p := range periods {
        if strings.EqualFold(p.Name, "Today") {
            return p
        }
    }
    return periods[0]
}

func (c *NWSClient) getJSON(ctx context.Context, url string, target interface{}) error {
    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return fmt.Errorf("failed to create request: %w", err)
    }

    req.Header.Set("User-Agent", UserAgent)
    req.Header.Set("Accept", "application/geo+json")

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("request failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("unexpected status: %d", resp.StatusCode)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("failed to read response: %w", err)
    }

    if err := json.Unmarshal(body, target); err != nil {
        return fmt.Errorf("failed to decode response: %w", err)
    }

    return nil
}