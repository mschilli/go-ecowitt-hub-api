# go-ecowitt-hub-api

Fetches live data from a Ecowitt GW2000 hub and offers convenience functions to
address individual fields by name.

## Example

```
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
```

## Author

Mike Schilli, m@perlmeister.com 2026

## License

Released under the [Apache 2.0](LICENSE)
