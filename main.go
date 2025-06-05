package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// WeatherForecast represents the forecast response structure
type WeatherForecast struct {
	ShortForecast    string `json:"shortForecast"`
	Temperature      int    `json:"temperature"`
	TemperatureUnit  string `json:"temperatureUnit"`
	TemperatureClass string `json:"temperatureClass"`
	DetailedForecast string `json:"detailedForecast,omitempty"`
}

// WeatherResponse represents the response from the NWS API for a given point (latitude, longitude)
type WeatherResponse struct {
	Properties struct {
		Forecast         string `json:"forecast"`
		RelativeLocation struct {
			Properties struct {
				City  string `json:"city"`
				State string `json:"state"`
			} `json:"properties"`
		} `json:"relativeLocation"`
	} `json:"properties"`
}

// ForecastPeriod represents a single forecast period in the response
type ForecastPeriod struct {
	ShortForecast    string  `json:"shortForecast"`
	Temperature      float64 `json:"temperature"`
	TemperatureUnit  string  `json:"temperatureUnit"`
	DetailedForecast string  `json:"detailedForecast"`
}

// LogRequest is the middleware that logs each GET request
func LogRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			log.Printf("GET request: %s %s at %s", r.Method, r.URL.Path, time.Now().Format(time.RFC3339))
		}
		next.ServeHTTP(w, r)
	})
}

// GetWeatherForecast fetches the weather forecast from the NWS API
func GetWeatherForecast(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	latitude := vars["latitude"]
	longitude := vars["longitude"]

	// Fetch data from National Weather Service API
	url := fmt.Sprintf("https://api.weather.gov/points/%s,%s", latitude, longitude)
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, "Unable to fetch data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Parse JSON response from NWS
	var result WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		http.Error(w, "Error decoding response", http.StatusInternalServerError)
		return
	}

	// Extract forecast URL
	forecastURL := result.Properties.Forecast
	if forecastURL == "" {
		http.Error(w, "No forecast data found", http.StatusInternalServerError)
		return
	}

	// Optionally log city and state if available
	if city, state := result.Properties.RelativeLocation.Properties.City, result.Properties.RelativeLocation.Properties.State; city != "" && state != "" {
		log.Printf("Request for city: %s, state: %s", city, state)
	}

	// Fetch the forecast
	resp, err = http.Get(forecastURL)
	if err != nil {
		http.Error(w, "Unable to fetch forecast", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Parse forecast data
	var forecastResult struct {
		Properties struct {
			Periods []ForecastPeriod `json:"periods"`
		} `json:"properties"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&forecastResult); err != nil {
		http.Error(w, "Error decoding forecast data", http.StatusInternalServerError)
		return
	}

	// Check if we have any forecast periods
	if len(forecastResult.Properties.Periods) == 0 {
		http.Error(w, "No forecast periods found", http.StatusInternalServerError)
		return
	}

	// Extract forecast data from the first period
	firstPeriod := forecastResult.Properties.Periods[0]
	shortForecast := firstPeriod.ShortForecast
	temperature := int(firstPeriod.Temperature)
	temperatureUnit := firstPeriod.TemperatureUnit
	detailedForecast := firstPeriod.DetailedForecast

	// Classify temperature
	var temperatureClass string
	if temperature > 85 {
		temperatureClass = "Hot"
	} else if temperature < 60 {
		temperatureClass = "Cold"
	} else {
		temperatureClass = "Moderate"
	}

	// Construct the WeatherForecast object
	forecast := WeatherForecast{
		ShortForecast:    shortForecast,
		Temperature:      temperature,
		TemperatureUnit:  temperatureUnit,
		TemperatureClass: temperatureClass,
		DetailedForecast: detailedForecast,
	}

	// Return the weather forecast as JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(forecast); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func main() {
	r := mux.NewRouter()

	// Apply the LogRequest middleware
	r.Use(LogRequest)

	// Define the weather forecast endpoint
	r.HandleFunc("/weather/{latitude}/{longitude}", GetWeatherForecast).Methods("GET")

	// Start the HTTP server
	port := ":8080"
	log.Printf("Server is running on %s", port)
	log.Fatal(http.ListenAndServe(port, r))
}
