package domain

import (
    "math"
    "testing"
)

func TestCategorizeTemperature(t *testing.T) {
    tests := []struct {
        name string
        temp float64
        want TemperatureCategory
    }{
        {"freezing is cold", 32, Cold},
        {"49 is cold", 49.9, Cold},
        {"50 is moderate", 50, Moderate},
        {"70 is moderate", 70, Moderate},
        {"79 is moderate", 79.9, Moderate},
        {"80 is hot", 80, Hot},
        {"100 is hot", 100, Hot},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := CategorizeTemperature(tt.temp)
            if got != tt.want {
                t.Errorf("CategorizeTemperature(%v) = %v, want %v", tt.temp, got, tt.want)
            }
        })
    }
}

func TestTemperatureCategory_String(t *testing.T) {
    if got := Cold.String(); got != "cold" {
        t.Errorf("Cold.String() = %q, want %q", got, "cold")
    }
    if got := Moderate.String(); got != "moderate" {
        t.Errorf("Moderate.String() = %q, want %q", got, "moderate")
    }
    if got := Hot.String(); got != "hot" {
        t.Errorf("Hot.String() = %q, want %q", got, "hot")
    }
    if got := TemperatureCategory(99).String(); got != "unknown" {
        t.Errorf("Unknown.String() = %q, want %q", got, "unknown")
    }
}

func TestNewCoordinates(t *testing.T) {
    tests := []struct {
        name    string
        lat     float64
        lon     float64
        wantErr bool
    }{
        {"new york", 40.7128, -74.0060, false},
        {"origin", 0, 0, false},
        {"north pole", 90, 0, false},
        {"south pole", -90, 0, false},
        {"date line", 0, 180, false},
        {"lat too high", 91, 0, true},
        {"lat too low", -91, 0, true},
        {"lon too high", 0, 181, true},
        {"lon too low", 0, -181, true},
        {"lat NaN", math.NaN(), 0, true},
        {"lon infinity", 0, math.Inf(1), true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            coords, err := NewCoordinates(tt.lat, tt.lon)
            if tt.wantErr {
                if err == nil {
                    t.Fatal("expected error, got nil")
                }
                if coords != nil {
                    t.Error("expected nil coords on error")
                }
                return
            }
            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
            if coords.Latitude != tt.lat || coords.Longitude != tt.lon {
                t.Errorf("got (%v,%v), want (%v,%v)", coords.Latitude, coords.Longitude, tt.lat, tt.lon)
            }
        })
    }
}

func TestCoordinates_String(t *testing.T) {
    c, _ := NewCoordinates(40.7128, -74.006)
    if got := c.String(); got != "40.7128,-74.006" {
        t.Errorf("String() = %q, want %q", got, "40.7128,-74.006")
    }
}

func TestNewWeather(t *testing.T) {
    tests := []struct {
        name      string
        forecast  string
        temp      float64
        category  TemperatureCategory
        wantErr   bool
    }{
        {"sunny day", "Sunny", 85, Hot, false},
        {"snowy day", "Snow Showers", 25, Cold, false},
        {"empty forecast", "", 70, Moderate, true},
        {"whitespace forecast", "   ", 70, Moderate, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            w, err := NewWeather(tt.forecast, tt.temp, tt.category)
            if tt.wantErr {
                if err == nil {
                    t.Fatal("expected error, got nil")
                }
                return
            }
            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
            if w.ShortForecast != tt.forecast {
                t.Errorf("ShortForecast = %q, want %q", w.ShortForecast, tt.forecast)
            }
            if w.Temperature != tt.temp {
                t.Errorf("Temperature = %v, want %v", w.Temperature, tt.temp)
            }
            if w.Category != tt.category {
                t.Errorf("Category = %v, want %v", w.Category, tt.category)
            }
        })
    }
}