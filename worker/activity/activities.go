package activity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"go.temporal.io/sdk/activity"

	weatherTypes "cityweather/worker/types"
)

// activity 1 - get coordiinates based on city
func GetCoordinatesActivity(ctx context.Context, city string) (weatherTypes.Coordinates, error) {
	url := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1", city)
	resp, err := http.Get(url)
	if err != nil {
		return weatherTypes.Coordinates{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var geo weatherTypes.GeoResponse
	if err := json.Unmarshal(body, &geo); err != nil {
		return weatherTypes.Coordinates{}, nil
	}

	if len(geo.Results) == 0 {
		return weatherTypes.Coordinates{}, fmt.Errorf("city not found")
	}

	return geo.Results[0], nil
}

// activity 2 -  get weather based on coordinates
func GetWeatherActivity(ctx context.Context, cords weatherTypes.Coordinates) (float64, error) {

	info := activity.GetInfo(ctx)

	if info.Attempt < 3 {
		log.Printf("[Attempt %d] Simulating API timeout for weather api...\n", info.Attempt)
		timeout := 2 * time.Second
		time.Sleep(timeout)
		return 0, fmt.Errorf("weather api error after : %v", timeout)
	}

	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current_weather=true", cords.Latitude, cords.Longitude)
	log.Printf("url : %s\n", url)
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var weather weatherTypes.WeatherResponse
	if err := json.Unmarshal(body, &weather); err != nil {
		return 0, nil
	}
	log.Printf("data : %v\n", weather)
	log.Printf("[Attempt %d] weather api success...\n", info.Attempt)

	return weather.CurrentWeather.Temperature, nil
}

// activity 3 - generate report activity
func GenerateReportActivity(ctx context.Context, city string, temp float64) (string, error) {
	report := fmt.Sprintf("Weather report : the current temperatur in %s is %0.1f c", city, temp)
	return report, nil
}

// activity 4 - send urgent alert
func SendWeatherAlertActivity(ctx context.Context, city string, temp float64, alertType string) error {
	fmt.Printf("[ALERT] - [External Action] Sending alert due to : %s with temperature : %.1f C on city : %s\n", alertType, temp, city)
	return nil
}

func SendSMSAlertActivity(ctx context.Context, city string, temp float64, alertType string) error {
	fmt.Printf("[ALERT] - [External Action] Sending sms alert due to : %s with temperature : %.1f C on city : %s\n", alertType, temp, city)
	return nil
}

func PhoneCallAlertActivity(ctx context.Context, city string, temp float64, alertType string) error {
	fmt.Printf("[ALERT] - [External Action] Phone  call alert due to : %s with temperature : %.1f C on city : %s\n", alertType, temp, city)
	return nil
}
