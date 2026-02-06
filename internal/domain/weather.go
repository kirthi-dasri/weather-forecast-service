package domain

import (
    "errors"
    "fmt"
    "math"
    "strings"
)

var (
    ErrInvalidLatitude      = errors.New("invalid latitude: must be between -90 and 90")
    ErrInvalidLongitude     = errors.New("invalid longitude: must be between -180 and 180")
    ErrInvalidShortForecast = errors.New("invalid short forecast: cannot be empty")
)

type TemperatureCategory int

const (
    Cold TemperatureCategory = iota
    Moderate
    Hot
)

func (tc TemperatureCategory) String() string {
    switch tc {
    case Cold:
        return "cold"
    case Moderate:
        return "moderate"
    case Hot:
        return "hot"
    default:
        return "unknown"
    }
}

func CategorizeTemperature(temp float64) TemperatureCategory {
    switch {
    case temp < 50:
        return Cold
    case temp >= 80:
        return Hot
    default:
        return Moderate
    }
}

type Coordinates struct {
    Latitude  float64
    Longitude float64
}

func NewCoordinates(lat, lon float64) (*Coordinates, error) {
    if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
        return nil, ErrInvalidLatitude
    }
    if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
        return nil, ErrInvalidLongitude
    }
    return &Coordinates{Latitude: lat, Longitude: lon}, nil
}

func (c *Coordinates) String() string {
    return fmt.Sprintf("%v,%v", c.Latitude, c.Longitude)
}

type Weather struct {
    ShortForecast string
    Temperature   float64
    Category      TemperatureCategory
}

func NewWeather(shortForecast string, temperature float64, category TemperatureCategory) (*Weather, error) {
    trimmed := strings.TrimSpace(shortForecast)
    if trimmed == "" {
        return nil, ErrInvalidShortForecast
    }
    return &Weather{
        ShortForecast: trimmed,
        Temperature:   temperature,
        Category:      category,
    }, nil
}