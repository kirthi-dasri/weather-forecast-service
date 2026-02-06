package service

import (
    "testing"
)

func TestNewWeatherService(t *testing.T) {
    _, err := NewWeatherService(nil)
    if err == nil {
        t.Fatal("expected error for nil client")
    }
}