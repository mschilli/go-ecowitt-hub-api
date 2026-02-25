// ecowittHubAPI connects to a Ecowitt GW2000 hub's internal web server and
// fetches live data of its sensors. It unwraps the JSON result and offers
// convenience functions to process or display the monitored samples.
package ecowittHubAPI

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	u "github.com/bcicen/go-units"
	"github.com/tidwall/gjson"
)

const Version = "v0.0.1"

type JSONField struct {
	fid  int
	id   string
	name string
	path string
}

type Client struct {
	ServerIP string
}

type Sample struct {
	Val  string
	Unit string
}

// These help extracting relevant data from the JSON response
var JSONFields = []JSONField{
	{fid: Temperature, path: "common_list", id: "0x02"},
	{fid: Humidity, path: "common_list", id: "0x07"},
	{fid: TemperatureFeelsLike, path: "common_list", id: "3"},
	{fid: PressureDelta, path: "common_list", id: "5"},
	{fid: DewPoint, path: "common_list", id: "0x03"},
	{fid: WindSpeed, path: "common_list", id: "0x0B"},
	{fid: WindGust, path: "common_list", id: "0x0C"},
	{fid: WindGustMaxToday, path: "common_list", id: "0x19"},
	{fid: SolarRadiation, path: "common_list", id: "0x15"},
	{fid: UVIndex, path: "common_list", id: "0x17"},
	{fid: WindDirection, path: "common_list", id: "0x0A"},

	{fid: Rain, path: "piezoRain", id: "srain_piezo"},
	{fid: RainDaily, path: "piezoRain", id: "0x0D"},
	{fid: RainRate, path: "piezoRain", id: "0x0E"},
	{fid: RainHourly, path: "piezoRain", id: "0x10"},
	{fid: RainWeekly, path: "piezoRain", id: "0x11"},
	{fid: RainMonthly, path: "piezoRain", id: "0x12"},
	{fid: RainYearly, path: "piezoRain", id: "0x13"},

	{fid: IndoorTemperature, path: "wh25", name: "intemp"},
	{fid: IndoorHumidity, path: "wh25", name: "inhumi"},
	{fid: PressureAbsolute, path: "wh25", name: "abs"},
	{fid: PressureRelative, path: "wh25", name: "rel"},

	{fid: DebugHeap, path: "debug", name: "heap"},
	{fid: DebugRuntime, path: "debug", name: "runtime"},
	{fid: DebugInterval, path: "debug", name: "usr_interval"},
	{fid: DebugIsChina, path: "debug", name: "is_cnip"},

	{fid: Battery, path: "piezoRain", id: "0x13", name: "voltage"},
	{fid: Capacitor, path: "piezoRain", id: "0x13", name: "battery"},
}

// Field ID constants
const (
	Temperature          = iota // Outdoor temperature (F)
	TemperatureFeelsLike        // Outdoor feels like temperature (F)
	Humidity                    // Outdoor humidity (%)
	PressureDelta               // Barometric pressure change (inHg)
	DewPoint                    // Dew point temperature (F)
	WindSpeed                   // Current wind speed (mph)
	WindGust                    // Recent wind gust speed (mph)
	WindGustMaxToday            // Max wind gust speed today (mph)
	SolarRadiation              // Solar radation on panel
	UVIndex                     // Solar UV Index
	WindDirection               // Wind angle in degrees (0=North)
	Rain                        // Rain
	RainDaily                   // Amount of rain so far today
	RainRate                    // Rate of rain in in/hour
	RainHourly                  // Rain fallen in the last hour
	RainWeekly                  // Rain fallen in the last week
	RainMonthly                 // Rain fallen in the last month
	RainYearly                  // Rain fallen in the last year
	IndoorTemperature           // Temperature measured by the hub (usually inside)
	IndoorHumidity              // Humidity measured by the hub (usually inside)
	PressureAbsolute            // Absolute barometric pressure in inHg
	PressureRelative            // Relative barometric pressure (corrected for elevation) in inHg
	DebugHeap                   // Hub-internal debug value. Heap size?
	DebugRuntime                // Hub uptime in seconds
	DebugInterval               // Sensor data update interval in seconds
	DebugIsChina                // Server in China
	Battery                     // AA battery voltage
	Capacitor                   // Solar rechargeable internal battery voltage
)

// NewClient creates a new web client to connect to the Ecowitt hub on the
// given IP later
func NewClient(serverIP string) *Client {
	return &Client{
		ServerIP: serverIP,
	}
}

// FetchAsRows combines fetching live samples from the hub, processing the
// result and returning an array of rows, one of each requested field (see
// field ID constants above). Each result row has three elements, the human
// readable field name, the obtained measurement, and the unit of measurement.
func (ewapi *Client) FetchAsRows(fields []int) ([][]string, error) {
	body, err := FetchJSON(LiveURL(ewapi.ServerIP))
	if err != nil {
		return [][]string{}, err
	}

	m, err := ParseJSON(body)
	if err != nil {
		return [][]string{}, err
	}

	return AsRows(fields, m), nil
}

// LiveURL returns the hub's http live data path for a given IP
func LiveURL(ip string) string {
	return "http://" + ip + "/get_livedata_info"
}

// FetchJSON performs a http request to the given URL and returns the body as a
// string.
func FetchJSON(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// ParseJSON takes apart the JSON response sent by the server and folds the
// (apparently historcally grown) holy mess into a hashmap that maps numeric
// field IDs (defined above) to measured values.
func ParseJSON(str string) (map[int]Sample, error) {
	data := map[int]Sample{}

	for _, field := range JSONFields {
		ewval := Sample{}

		if field.id != "" {
			path := fmt.Sprintf(`%s.#(id=="%s")`, field.path, field.id)
			valPath := path + ".val"
			unitPath := path + ".unit"
			if field.name != "" {
				valPath = path + "." + field.name
				unitPath = path + "." + "bogus"
			}
			ewval.Val = gjson.Get(str, valPath).String()
			ewval.Unit = gjson.Get(str, unitPath).String()
		} else if field.name != "" {
			path := field.path + ".0." + field.name
			ewval.Val = gjson.Get(str, path).String()
			ewval.Unit = gjson.Get(str, field.path+".0.unit").String()
		}

		parts := strings.Split(ewval.Val, " ")
		if len(parts) > 1 {
			ewval.Val = parts[0]
			ewval.Unit = parts[1]
		}

		if strings.HasSuffix(ewval.Val, "%") {
			ewval.Val = ewval.Val[:len(ewval.Val)-1]
			ewval.Unit = "%"
		}

		data[field.fid] = ewval
	}

	return data, nil
}

// AsRows() takes an array of field IDs (defined above) and extracts the
// corresponding values from the map given as a 2nd parameter (which
// JSONParse() above provides).  Back comes an array of rows, each with three
// elements, a human readable field name, its measured value, and its unit.
func AsRows(fields []int, data map[int]Sample) [][]string {
	rows := [][]string{}
	dmap := ToStringMap()

	for _, field := range fields {
		v := data[field]
		rows = append(rows, []string{dmap[field], v.Val, v.Unit})
	}

	return rows
}

// ToStringMap returns a hashmap that maps numerical field IDs to human
// readable names.  May get locale support at some point if needed.
func ToStringMap() map[int]string {
	return map[int]string{
		Temperature:          "Temperature",
		TemperatureFeelsLike: "Feels like",
		Humidity:             "Humidity",
		PressureDelta:        "Pressure delta",
		DewPoint:             "Dew point",
		WindSpeed:            "Wind speed",
		WindGust:             "Wind gusts",
		WindGustMaxToday:     "Max wind gusts today",
		SolarRadiation:       "Solar radiation",
		UVIndex:              "UV index",
		WindDirection:        "Wind direction",
		Rain:                 "Rain",
		RainDaily:            "Daily rain",
		RainRate:             "Rain rate",
		RainHourly:           "Hourly rain",
		RainWeekly:           "Weekly rain",
		RainMonthly:          "Monthly rain",
		RainYearly:           "Yearly rain",
		IndoorTemperature:    "Indoor Temperature",
		IndoorHumidity:       "Indoor Humidity",
		PressureAbsolute:     "Absolute Pressure",
		PressureRelative:     "Relative Pressure",
		DebugHeap:            "Heap",
		DebugRuntime:         "Runtime",
		DebugInterval:        "Interval",
		DebugIsChina:         "Use China server",
		Battery:              "Battery",
		Capacitor:            "Capacitor",
	}
}

// ToMetric() converts a measured value to metric units from the imperial units
// provided by the hub by default. Converts "F" to "C", "mph" to "km/h", "in"
// to "mm".  Leaves units already in metric alone.
func ToMetric(v string, unit string) (string, string) {
	if unit == "F" ||
		unit == "mph" ||
		unit == "in" ||
		unit == "inHg" ||
		unit == "in/Hr" {
		v, unit = Convert(v, unit)
	}

	return v, unit
}

// Convert() converts a measured value to metric units from the imperial units
// provided by the hub by default.
func Convert(v string, unit string) (string, string) {
	vf, err := strconv.ParseFloat(v, 64)
	if err != nil {
		panic(err)
	}
	rf := u.Value{}
	ru := ""

	switch unit {
	case "C":
		rf = u.MustConvertFloat(vf, u.Celsius, u.Fahrenheit)
		ru = "F"
	case "F":
		rf = u.MustConvertFloat(vf, u.Fahrenheit, u.Celsius)
		ru = "C"
	case "mph":
		rf = u.MustConvertFloat(vf, u.Mile, u.KiloMeter)
		ru = "km/h"
	case "km/h":
		rf = u.MustConvertFloat(vf, u.KiloMeter, u.Mile)
		ru = "mph"
	case "in":
		rf = u.MustConvertFloat(vf, u.Inch, u.MilliMeter)
		ru = "mm"
	case "mm":
		rf = u.MustConvertFloat(vf, u.MilliMeter, u.Inch)
		ru = "in"
	case "inHg":
		rf = u.MustConvertFloat(vf, u.Inch, u.MilliMeter)
		ru = "mmHg"
	case "mmHg":
		rf = u.MustConvertFloat(vf, u.MilliMeter, u.Inch)
		ru = "inHg"
	case "in/Hr":
		rf = u.MustConvertFloat(vf, u.Inch, u.MilliMeter)
		ru = "mm/Hr"
	case "mm/Hr":
		rf = u.MustConvertFloat(vf, u.MilliMeter, u.Inch)
		ru = "in/Hr"
	}

	opts := u.FmtOptions{
		Precision: 1,
	}

	return string(rf.Fmt(opts)), ru
}
