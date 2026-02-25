package main

import (
	"fmt"
	ew "github.com/mschilli/go-ecowitt-hub-api"
)

func main() {
	cli := ew.NewClient("192.168.1.184")

	rows, err := cli.FetchAsRows([]int{
		ew.Temperature,
		ew.IndoorTemperature,
		ew.Humidity,
		ew.IndoorHumidity,
		ew.DewPoint,
		ew.WindSpeed,
		ew.WindGust,
		ew.WindGustMaxToday,
		ew.SolarRadiation,
		ew.UVIndex,
		ew.WindDirection,
		ew.Rain,
		ew.RainRate,
		ew.RainDaily,
		ew.RainMonthly,
		ew.PressureAbsolute,
		ew.PressureDelta,
	})

	if err != nil {
		panic(err)
	}

	for _, row := range rows {
		fmt.Printf("%s: %s\n", row[0], row[1])
	}
}
