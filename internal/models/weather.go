package models

import "time"

// WeatherRequest represents a weather API request
type WeatherRequest struct {
	City      string  `form:"city" json:"city"`
	Country   string  `form:"country" json:"country"`
	Latitude  float64 `form:"lat" json:"lat"`
	Longitude float64 `form:"lon" json:"lon"`
	Units     string  `form:"units" json:"units"`
	Language  string  `form:"lang" json:"lang"`
}

// ForecastRequest represents a weather forecast API request
type ForecastRequest struct {
	WeatherRequest
	Days int `form:"days" json:"days"`
}

// WeatherResponse represents the weather API response
type WeatherResponse struct {
	Location    LocationInfo    `json:"location"`
	Current     CurrentWeather  `json:"current"`
	Timestamp   time.Time       `json:"timestamp"`
	Source      string          `json:"source"`
}

// ForecastResponse represents the weather forecast API response
type ForecastResponse struct {
	Location  LocationInfo      `json:"location"`
	Current   CurrentWeather    `json:"current"`
	Forecast  []ForecastDay     `json:"forecast"`
	Timestamp time.Time         `json:"timestamp"`
	Source    string            `json:"source"`
}

// LocationInfo represents location information
type LocationInfo struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// CurrentWeather represents current weather conditions
type CurrentWeather struct {
	Temperature     float64           `json:"temperature"`
	FeelsLike       float64           `json:"feels_like"`
	Humidity        int               `json:"humidity"`
	Pressure        float64           `json:"pressure"`
	Visibility      float64           `json:"visibility"`
	UVIndex         float64           `json:"uv_index"`
	Condition       WeatherCondition  `json:"condition"`
	Wind            WindInfo          `json:"wind"`
	Precipitation   PrecipitationInfo `json:"precipitation"`
	LastUpdated     time.Time         `json:"last_updated"`
}

// ForecastDay represents weather forecast for a specific day
type ForecastDay struct {
	Date        time.Time        `json:"date"`
	Day         DayWeather       `json:"day"`
	Night       NightWeather     `json:"night"`
	Condition   WeatherCondition `json:"condition"`
	Sunrise     time.Time        `json:"sunrise"`
	Sunset      time.Time        `json:"sunset"`
	Moonrise    time.Time        `json:"moonrise"`
	Moonset     time.Time        `json:"moonset"`
	MoonPhase   string           `json:"moon_phase"`
}

// WeatherCondition represents weather condition details
type WeatherCondition struct {
	Main        string `json:"main"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Code        int    `json:"code"`
}

// WindInfo represents wind information
type WindInfo struct {
	Speed     float64 `json:"speed"`
	Direction int     `json:"direction"`
	Gust      float64 `json:"gust"`
}

// PrecipitationInfo represents precipitation information
type PrecipitationInfo struct {
	Rain1h float64 `json:"rain_1h"`
	Rain3h float64 `json:"rain_3h"`
	Snow1h float64 `json:"snow_1h"`
	Snow3h float64 `json:"snow_3h"`
}

// DayWeather represents daytime weather
type DayWeather struct {
	MaxTemperature float64 `json:"max_temperature"`
	MinTemperature float64 `json:"min_temperature"`
	AvgTemperature float64 `json:"avg_temperature"`
	Humidity       int     `json:"humidity"`
	Wind           WindInfo `json:"wind"`
}

// NightWeather represents nighttime weather
type NightWeather struct {
	Temperature float64  `json:"temperature"`
	Humidity    int      `json:"humidity"`
	Wind        WindInfo `json:"wind"`
}

// OpenWeatherMapResponse represents the raw response from OpenWeatherMap API
type OpenWeatherMapResponse struct {
	Coord struct {
		Lon float64 `json:"lon"`
		Lat float64 `json:"lat"`
	} `json:"coord"`
	Weather []struct {
		ID          int    `json:"id"`
		Main        string `json:"main"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
	} `json:"weather"`
	Base string `json:"base"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		TempMin   float64 `json:"temp_min"`
		TempMax   float64 `json:"temp_max"`
		Pressure  int     `json:"pressure"`
		Humidity  int     `json:"humidity"`
		SeaLevel  int     `json:"sea_level"`
		GrndLevel int     `json:"grnd_level"`
	} `json:"main"`
	Visibility int `json:"visibility"`
	Wind       struct {
		Speed float64 `json:"speed"`
		Deg   int     `json:"deg"`
		Gust  float64 `json:"gust"`
	} `json:"wind"`
	Rain struct {
		OneH   float64 `json:"1h"`
		ThreeH float64 `json:"3h"`
	} `json:"rain"`
	Snow struct {
		OneH   float64 `json:"1h"`
		ThreeH float64 `json:"3h"`
	} `json:"snow"`
	Clouds struct {
		All int `json:"all"`
	} `json:"clouds"`
	Dt  int64 `json:"dt"`
	Sys struct {
		Type    int    `json:"type"`
		ID      int    `json:"id"`
		Country string `json:"country"`
		Sunrise int64  `json:"sunrise"`
		Sunset  int64  `json:"sunset"`
	} `json:"sys"`
	Timezone int    `json:"timezone"`
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Cod      int    `json:"cod"`
}

// OpenWeatherMapForecastResponse represents the raw forecast response from OpenWeatherMap API
type OpenWeatherMapForecastResponse struct {
	Cod     string `json:"cod"`
	Message int    `json:"message"`
	Cnt     int    `json:"cnt"`
	List    []struct {
		Dt   int64 `json:"dt"`
		Main struct {
			Temp      float64 `json:"temp"`
			FeelsLike float64 `json:"feels_like"`
			TempMin   float64 `json:"temp_min"`
			TempMax   float64 `json:"temp_max"`
			Pressure  int     `json:"pressure"`
			SeaLevel  int     `json:"sea_level"`
			GrndLevel int     `json:"grnd_level"`
			Humidity  int     `json:"humidity"`
			TempKf    float64 `json:"temp_kf"`
		} `json:"main"`
		Weather []struct {
			ID          int    `json:"id"`
			Main        string `json:"main"`
			Description string `json:"description"`
			Icon        string `json:"icon"`
		} `json:"weather"`
		Clouds struct {
			All int `json:"all"`
		} `json:"clouds"`
		Wind struct {
			Speed float64 `json:"speed"`
			Deg   int     `json:"deg"`
			Gust  float64 `json:"gust"`
		} `json:"wind"`
		Visibility int     `json:"visibility"`
		Pop        float64 `json:"pop"`
		Rain       struct {
			ThreeH float64 `json:"3h"`
		} `json:"rain"`
		Snow struct {
			ThreeH float64 `json:"3h"`
		} `json:"snow"`
		Sys struct {
			Pod string `json:"pod"`
		} `json:"sys"`
		DtTxt string `json:"dt_txt"`
	} `json:"list"`
	City struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Coord struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"coord"`
		Country    string `json:"country"`
		Population int    `json:"population"`
		Timezone   int    `json:"timezone"`
		Sunrise    int64  `json:"sunrise"`
		Sunset     int64  `json:"sunset"`
	} `json:"city"`
}
