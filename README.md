<<<<<<< HEAD
# weather-forecast-service
Weather Forecast Service
=======
# Weather Forecast Service

A Go HTTP service that returns weather forecasts using the National Weather Service (NWS) API. Pass in latitude/longitude and get back today's forecast with a temperature category.

## Project Structure

```
weather-forecast-service/
├── main.go
├── go.mod
├── Makefile
├── .gitignore
└── internal/
    ├── config/
    │   └── config.go
    ├── domain/
    │   ├── weather.go
    │   └── weather_test.go
    ├── handler/
    │   ├── handler.go
    │   └── handler_test.go
    ├── repository/
    │   └── nws_client.go
    └── service/
        ├── service.go
        └── service_test.go
```

## Getting Started

```bash
go mod download
make run
```

## API

### Get Forecast

```
GET /forecast?lat={latitude}&lon={longitude}
```

| Parameter | Type   | Required | Description            |
|-----------|--------|----------|------------------------|
| lat       | number | Yes      | Latitude (-90 to 90)   |
| lon       | number | Yes      | Longitude (-180 to 180)|

**Response:**
```json
{
  "shortForecast": "Partly Cloudy",
  "temperature": 72.0,
  "temperatureCategory": "moderate"
}
```

**Temperature Categories:**
- **hot**: ≥ 80°F
- **moderate**: 50°F – 79°F
- **cold**: < 50°F

### Health Check

```
GET /health
```

```json
{
  "status": "healthy"
}
```

## Examples

```bash
# New York
curl "http://localhost:8080/forecast?lat=40.7128&lon=-74.0060"

# Los Angeles
curl "http://localhost:8080/forecast?lat=34.0522&lon=-118.2437"
```

## Configuration

| Variable     | Default                   | Description          |
|--------------|---------------------------|----------------------|
| SERVER       | `:8080`                   | Server address       |
| NWS_BASE_URL | `https://api.weather.gov` | NWS API base URL     |
| HTTP_TIMEOUT | `30s`                     | Request timeout      |

## Tests

```bash
make test
```

## Notes

- Uses the NWS API — only works for US locations
- Temperatures are in Fahrenheit
- Returns today's forecast, falls back to first available period
>>>>>>> ad31e1b (Initial commit: weather forecast service)
