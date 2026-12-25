package main

import (
	cfg "demo-weather/config"
	"demo-weather/geo"
	"fmt"
)

func main() {
	fmt.Println("Weather application started")

	config, err := cfg.NewConfig()

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%+v\n", config)

	geoData, err := geo.GetMyLocation(config.City)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(geoData.City)
}
