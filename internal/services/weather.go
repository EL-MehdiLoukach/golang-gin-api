package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/config"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/models"
)

// WeatherService handles weather-related operations
type WeatherService struct {
	config     *config.Config
	httpClient *http.Client
}

// NewWeatherService creates a new weather service
func NewWeatherService(cfg *config.Config) *WeatherService {
	return &WeatherService{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetCurrentWeather gets current weather data
func (s *WeatherService) GetCurrentWeather(ctx context.Context, req *models.WeatherRequest) (*models.WeatherResponse, error) {
	if s.config.OpenWeather.APIKey == "" {
		return nil, errors.New("OpenWeatherMap API key not configured")
	}

	// Build API URL
	apiURL, err := s.buildCurrentWeatherURL(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build API URL: %w", err)
	}

	// Make HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenWeatherMap API returned status %d", resp.StatusCode)
	}

	// Parse response
	var owmResp models.OpenWeatherMapResponse
	if err := json.NewDecoder(resp.Body).Decode(&owmResp); err != nil {
		return nil, fmt.Errorf("failed to decode API response: %w", err)
	}

	// Convert to our response format
	weatherResp := s.convertCurrentWeatherResponse(&owmResp)
	return weatherResp, nil
}

// GetWeatherForecast gets weather forecast data
func (s *WeatherService) GetWeatherForecast(ctx context.Context, req *models.ForecastRequest) (*models.ForecastResponse, error) {
	if s.config.OpenWeather.APIKey == "" {
		return nil, errors.New("OpenWeatherMap API key not configured")
	}

	// Build API URL
	apiURL, err := s.buildForecastURL(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build API URL: %w", err)
	}

	// Make HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenWeatherMap API returned status %d", resp.StatusCode)
	}

	// Parse response
	var owmResp models.OpenWeatherMapForecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&owmResp); err != nil {
		return nil, fmt.Errorf("failed to decode API response: %w", err)
	}

	// Convert to our response format
	forecastResp := s.convertForecastResponse(&owmResp)
	return forecastResp, nil
}

// ValidateWeatherRequest validates a weather request
func (s *WeatherService) ValidateWeatherRequest(req *models.WeatherRequest) error {
	// Check if either city or coordinates are provided
	hasCity := req.City != ""
	hasCoordinates := req.Latitude != 0 && req.Longitude != 0

	if !hasCity && !hasCoordinates {
		return errors.New("either city name or coordinates (lat, lon) must be provided")
	}

	// Validate coordinates if provided
	if hasCoordinates {
		if req.Latitude < -90 || req.Latitude > 90 {
			return errors.New("latitude must be between -90 and 90")
		}
		if req.Longitude < -180 || req.Longitude > 180 {
			return errors.New("longitude must be between -180 and 180")
		}
	}

	// Set default units if not provided
	if req.Units == "" {
		req.Units = "metric"
	}

	// Validate units
	validUnits := []string{"metric", "imperial", "kelvin"}
	isValidUnit := false
	for _, unit := range validUnits {
		if req.Units == unit {
			isValidUnit = true
			break
		}
	}
	if !isValidUnit {
		return errors.New("units must be one of: metric, imperial, kelvin")
	}

	return nil
}

// buildCurrentWeatherURL builds the OpenWeatherMap current weather API URL
func (s *WeatherService) buildCurrentWeatherURL(req *models.WeatherRequest) (string, error) {
	baseURL := s.config.OpenWeather.BaseURL + "/weather"

	params := url.Values{}
	params.Add("appid", s.config.OpenWeather.APIKey)

	// Add location parameters
	if req.City != "" {
		cityQuery := req.City
		if req.Country != "" {
			cityQuery += "," + req.Country
		}
		params.Add("q", cityQuery)
	} else if req.Latitude != 0 && req.Longitude != 0 {
		params.Add("lat", fmt.Sprintf("%.6f", req.Latitude))
		params.Add("lon", fmt.Sprintf("%.6f", req.Longitude))
	}

	// Add optional parameters
	if req.Units != "" {
		params.Add("units", req.Units)
	}
	if req.Language != "" {
		params.Add("lang", req.Language)
	}

	return baseURL + "?" + params.Encode(), nil
}

// buildForecastURL builds the OpenWeatherMap forecast API URL
func (s *WeatherService) buildForecastURL(req *models.ForecastRequest) (string, error) {
	baseURL := s.config.OpenWeather.BaseURL + "/forecast"

	params := url.Values{}
	params.Add("appid", s.config.OpenWeather.APIKey)

	// Add location parameters
	if req.City != "" {
		cityQuery := req.City
		if req.Country != "" {
			cityQuery += "," + req.Country
		}
		params.Add("q", cityQuery)
	} else if req.Latitude != 0 && req.Longitude != 0 {
		params.Add("lat", fmt.Sprintf("%.6f", req.Latitude))
		params.Add("lon", fmt.Sprintf("%.6f", req.Longitude))
	}

	// Add optional parameters
	if req.Units != "" {
		params.Add("units", req.Units)
	}
	if req.Language != "" {
		params.Add("lang", req.Language)
	}

	// Limit forecast days (OpenWeatherMap 5-day forecast API returns 40 entries - 8 per day)
	if req.Days > 0 && req.Days <= 5 {
		cnt := req.Days * 8
		params.Add("cnt", fmt.Sprintf("%d", cnt))
	}

	return baseURL + "?" + params.Encode(), nil
}

// convertCurrentWeatherResponse converts OpenWeatherMap response to our format
func (s *WeatherService) convertCurrentWeatherResponse(owmResp *models.OpenWeatherMapResponse) *models.WeatherResponse {
	var condition models.WeatherCondition
	if len(owmResp.Weather) > 0 {
		condition = models.WeatherCondition{
			Main:        owmResp.Weather[0].Main,
			Description: owmResp.Weather[0].Description,
			Icon:        owmResp.Weather[0].Icon,
			Code:        owmResp.Weather[0].ID,
		}
	}

	return &models.WeatherResponse{
		Location: models.LocationInfo{
			Name:      owmResp.Name,
			Country:   owmResp.Sys.Country,
			Latitude:  owmResp.Coord.Lat,
			Longitude: owmResp.Coord.Lon,
		},
		Current: models.CurrentWeather{
			Temperature: owmResp.Main.Temp,
			FeelsLike:   owmResp.Main.FeelsLike,
			Humidity:    owmResp.Main.Humidity,
			Pressure:    float64(owmResp.Main.Pressure),
			Visibility:  float64(owmResp.Visibility),
			Condition:   condition,
			Wind: models.WindInfo{
				Speed:     owmResp.Wind.Speed,
				Direction: owmResp.Wind.Deg,
				Gust:      owmResp.Wind.Gust,
			},
			Precipitation: models.PrecipitationInfo{
				Rain1h: owmResp.Rain.OneH,
				Rain3h: owmResp.Rain.ThreeH,
				Snow1h: owmResp.Snow.OneH,
				Snow3h: owmResp.Snow.ThreeH,
			},
			LastUpdated: time.Unix(owmResp.Dt, 0),
		},
		Timestamp: time.Now(),
		Source:    "OpenWeatherMap",
	}
}

// convertForecastResponse converts OpenWeatherMap forecast response to our format
func (s *WeatherService) convertForecastResponse(owmResp *models.OpenWeatherMapForecastResponse) *models.ForecastResponse {
	var current models.CurrentWeather
	var forecast []models.ForecastDay

	// Use first entry as current weather
	if len(owmResp.List) > 0 {
		first := owmResp.List[0]
		var condition models.WeatherCondition
		if len(first.Weather) > 0 {
			condition = models.WeatherCondition{
				Main:        first.Weather[0].Main,
				Description: first.Weather[0].Description,
				Icon:        first.Weather[0].Icon,
				Code:        first.Weather[0].ID,
			}
		}

		current = models.CurrentWeather{
			Temperature: first.Main.Temp,
			FeelsLike:   first.Main.FeelsLike,
			Humidity:    first.Main.Humidity,
			Pressure:    float64(first.Main.Pressure),
			Condition:   condition,
			Wind: models.WindInfo{
				Speed:     first.Wind.Speed,
				Direction: first.Wind.Deg,
				Gust:      first.Wind.Gust,
			},
			LastUpdated: time.Unix(first.Dt, 0),
		}
	}

	// Group forecast entries by day
	dayMap := make(map[string]*models.ForecastDay)
	for _, entry := range owmResp.List {
		date := time.Unix(entry.Dt, 0).Format("2006-01-02")

		if _, exists := dayMap[date]; !exists {
			var condition models.WeatherCondition
			if len(entry.Weather) > 0 {
				condition = models.WeatherCondition{
					Main:        entry.Weather[0].Main,
					Description: entry.Weather[0].Description,
					Icon:        entry.Weather[0].Icon,
					Code:        entry.Weather[0].ID,
				}
			}

			dayMap[date] = &models.ForecastDay{
				Date:      time.Unix(entry.Dt, 0),
				Condition: condition,
				Day: models.DayWeather{
					MaxTemperature: entry.Main.TempMax,
					MinTemperature: entry.Main.TempMin,
					AvgTemperature: entry.Main.Temp,
					Humidity:       entry.Main.Humidity,
					Wind: models.WindInfo{
						Speed:     entry.Wind.Speed,
						Direction: entry.Wind.Deg,
						Gust:      entry.Wind.Gust,
					},
				},
			}
		} else {
			// Update min/max temperatures
			if entry.Main.TempMax > dayMap[date].Day.MaxTemperature {
				dayMap[date].Day.MaxTemperature = entry.Main.TempMax
			}
			if entry.Main.TempMin < dayMap[date].Day.MinTemperature {
				dayMap[date].Day.MinTemperature = entry.Main.TempMin
			}
		}
	}

	// Convert map to slice
	for _, day := range dayMap {
		forecast = append(forecast, *day)
	}

	return &models.ForecastResponse{
		Location: models.LocationInfo{
			Name:      owmResp.City.Name,
			Country:   owmResp.City.Country,
			Latitude:  owmResp.City.Coord.Lat,
			Longitude: owmResp.City.Coord.Lon,
		},
		Current:   current,
		Forecast:  forecast,
		Timestamp: time.Now(),
		Source:    "OpenWeatherMap",
	}
}
