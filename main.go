package main

import (
	cfg "demo-weather/config"
	"demo-weather/geo"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Weather application started")

	config, err := cfg.NewConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%+v\n", config)
	geoClient := geo.NewClient(nil, "")
	geoData, err := geoClient.GetMyLocation(config.City)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(geoData.City)
}
