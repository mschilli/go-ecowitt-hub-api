package ecowittHubAPI

import (
	"io/ioutil"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const TestJSON = "data/fetch.json"

func TestParse(t *testing.T) {
	buf, err := ioutil.ReadFile(TestJSON)
	if err != nil {
		panic(err)
	}

	m, err := ParseJSON(string(buf))
	if err != nil {
		panic(err)
	}

	want := map[int]Sample{
		Temperature:          Sample{Val: "44.6", Unit: "F"},
		Humidity:             Sample{Val: "70", Unit: "%"},
		TemperatureFeelsLike: Sample{Val: "44.61", Unit: "F"},
		PressureDelta:        Sample{Val: "0.089", Unit: "inHg"},

		DewPoint: Sample{Val: "35.4", Unit: "F"},

		WindSpeed:        Sample{Val: "2.46", Unit: "mph"},
		WindGust:         Sample{Val: "4.03", Unit: "mph"},
		WindGustMaxToday: Sample{Val: "14.32", Unit: "mph"},

		SolarRadiation: Sample{Val: "0.01", Unit: "W/m2"},
		UVIndex:        Sample{Val: "1", Unit: ""},
		WindDirection:  Sample{Val: "156", Unit: ""},

		Rain:        Sample{Val: "0", Unit: ""},
		RainHourly:  Sample{Val: "0.00", Unit: "in"},
		RainDaily:   Sample{Val: "0.00", Unit: "in"},
		RainWeekly:  Sample{Val: "4.51", Unit: "in"},
		RainMonthly: Sample{Val: "5.22", Unit: "in"},
		RainYearly:  Sample{Val: "5.29", Unit: "in"},

		RainRate:          Sample{Val: "0.01", Unit: "in/Hr"},
		IndoorTemperature: Sample{Val: "64.9", Unit: "F"},
		IndoorHumidity:    Sample{Val: "64", Unit: "%"},

		PressureAbsolute: Sample{Val: "29.91", Unit: "inHg"},
		PressureRelative: Sample{Val: "29.91", Unit: "inHg"},

		DebugHeap:     Sample{Val: "101672", Unit: ""},
		DebugRuntime:  Sample{Val: "1507092", Unit: ""},
		DebugInterval: Sample{Val: "60", Unit: ""},
		DebugIsChina:  Sample{Val: "false", Unit: ""},

		Battery:   Sample{Val: "2.98", Unit: ""},
		Capacitor: Sample{Val: "5", Unit: ""},
	}

	if diff := cmp.Diff(want, m); diff != "" {
		t.Fatalf("mismatch (-want +got):\n%s", diff)
	}
}

func TestString(t *testing.T) {
	buf, err := ioutil.ReadFile(TestJSON)
	if err != nil {
		panic(err)
	}

	m, err := ParseJSON(string(buf))
	if err != nil {
		panic(err)
	}

	str := AsRows([]int{
		Temperature,
		Humidity,
		SolarRadiation,
		UVIndex,
	}, m)

	want := [][]string{
		[]string{"Temperature", "44.6", "F"},
		[]string{"Humidity", "70", "%"},
		[]string{"Solar radiation", "0.01", "W/m2"},
		[]string{"UV index", "1", ""},
	}

	if diff := cmp.Diff(want, str); diff != "" {
		t.Fatalf("mismatch (-want +got):\n%s", diff)
	}
}
