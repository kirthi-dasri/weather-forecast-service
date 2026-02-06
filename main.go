package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os/signal"
    "syscall"
    "time"

    "github.com/weather-forecast-service/internal/config"
    "github.com/weather-forecast-service/internal/handler"
    "github.com/weather-forecast-service/internal/repository"
    "github.com/weather-forecast-service/internal/service"
)

var (
    Version   string
    BuildTime string
    GitCommit string
)

func main() {
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("failed to load config: %v", err)
    }

    log.Printf("starting weather forecast service on %s", cfg.Server)

    nwsClient, err := repository.NewNWSClient(cfg.NWSBaseURL, cfg.HTTPTimeout)
    if err != nil {
        log.Fatalf("nws client init failed: %v", err)
    }

    weatherSvc, err := service.NewWeatherService(nwsClient)
    if err != nil {
        log.Fatalf("weather service init failed: %v", err)
    }

    h, err := handler.NewWeatherHandler(weatherSvc)
    if err != nil {
        log.Fatalf("handler init failed: %v", err)
    }

    mux := http.NewServeMux()
    h.RegisterRoutes(mux)
    mux.HandleFunc("/health", healthCheck)

    srv := &http.Server{
        Addr:         cfg.Server,
        Handler:      mux,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    errCh := make(chan error, 1)
    go func() {
        log.Printf("listening on %s", cfg.Server)
        errCh <- srv.ListenAndServe()
    }()

    select {
    case <-ctx.Done():
        log.Println("shutting down...")
        shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        if err := srv.Shutdown(shutdownCtx); err != nil {
            log.Printf("shutdown error: %v", err)
        }
    case err := <-errCh:
        if err != nil && err != http.ErrServerClosed {
            log.Fatalf("server error: %v", err)
        }
    }
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprint(w, `{"status":"healthy"}`)
}