package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/mukhinfa/weather_bot/configs"
	"github.com/mukhinfa/weather_bot/internal/client/http/geocoding"
	"github.com/mukhinfa/weather_bot/internal/client/http/open_meteo"
)

func main() {
	_ = configs.LoadConfig()

	http.HandleFunc("/", greet)
	http.ListenAndServe(":8080", nil)

}

func greet(w http.ResponseWriter, r *http.Request) {
	weather, err := job()
	if err != nil {
		log.Println(err)
	}
	fmt.Fprintf(w, "Привет! Температура %v градусов", weather.Current.Temperature2m)
}

func job() (open_meteo.Response, error) {
	httpClient := &http.Client{
		Timeout: 60 * time.Second,
	}

	geoClient := geocoding.NewClient(httpClient)
	weatherClient := open_meteo.NewClient(httpClient)

	location, err := geoClient.GetLocation("moscow")

	if err != nil {
		log.Println(err)
	}

	weather, err := weatherClient.GetTemperature(
		location.Latitude,
		location.Longitude,
	)
	if err != nil {
		log.Println(err)
		return open_meteo.Response{}, err
	}

	return weather, nil
}
