package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/shaninalex/today/app/platform/secure"
	"github.com/shaninalex/today/app/platform/utils"
)

type Weather struct {
	key secure.Secret
}

func NewWeather() *Weather {
	return &Weather{
		key: secure.Secret(os.Getenv("WEATHER_API_KEY")),
	}
}

func (s *Weather) GetData(q string) (WeatherData, error) {
	url := fmt.Sprintf("https://api.weatherapi.com/v1/current.json?key=%s&q=%s", s.key.Reveal(), q)
	var d WeatherData
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return d, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return d, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return d, err
	}

	if err = json.Unmarshal(body, &d); err != nil {
		return d, err
	}

	return d, nil
}

type WeatherProvider struct {
	p *Weather
}

func NewWeatherProvider(opt map[string]any) *WeatherProvider {
	return &WeatherProvider{
		p: NewWeather(),
	}
}
func (s *WeatherProvider) Name() string { return "weather" }
func (s *WeatherProvider) RequestData() (any, error) {
	// return s.p.GetData("49.4105227,26.9128588")
	return utils.ReadJson[WeatherData]("./resources/response_examples/weather.json")
}

type WeatherData struct {
	Location Location `json:"location"`
	Current  Current  `json:"current"`
}

type Location struct {
	Name           string  `json:"name"`
	Region         string  `json:"region"`
	Country        string  `json:"country"`
	Lat            float64 `json:"lat"`
	Lon            float64 `json:"lon"`
	TzID           string  `json:"tz_id"`
	LocaltimeEpoch int     `json:"localtime_epoch"`
	Localtime      string  `json:"localtime"`
}

type Condition struct {
	Text string `json:"text"`
	Icon string `json:"icon"`
	Code int    `json:"code"`
}

type Current struct {
	LastUpdatedEpoch int       `json:"last_updated_epoch"`
	LastUpdated      string    `json:"last_updated"`
	TempC            float64   `json:"temp_c"`
	TempF            float64   `json:"temp_f"`
	IsDay            int       `json:"is_day"`
	Condition        Condition `json:"condition"`
	WindMph          float64   `json:"wind_mph"`
	WindKph          float64   `json:"wind_kph"`
	WindDegree       int       `json:"wind_degree"`
	WindDir          string    `json:"wind_dir"`
	PressureMb       float64   `json:"pressure_mb"`
	PressureIn       float64   `json:"pressure_in"`
	PrecipMm         float64   `json:"precip_mm"`
	PrecipIn         float64   `json:"precip_in"`
	Humidity         int       `json:"humidity"`
	Cloud            int       `json:"cloud"`
	FeelslikeC       float64   `json:"feelslike_c"`
	FeelslikeF       float64   `json:"feelslike_f"`
	WindchillC       float64   `json:"windchill_c"`
	WindchillF       float64   `json:"windchill_f"`
	HeatindexC       float64   `json:"heatindex_c"`
	HeatindexF       float64   `json:"heatindex_f"`
	DewpointC        float64   `json:"dewpoint_c"`
	DewpointF        float64   `json:"dewpoint_f"`
	VisKm            float64   `json:"vis_km"`
	VisMiles         float64   `json:"vis_miles"`
	Uv               float64   `json:"uv"`
	GustMph          float64   `json:"gust_mph"`
	GustKph          float64   `json:"gust_kph"`
	WillItRain       int       `json:"will_it_rain"`
	ChanceOfRain     int       `json:"chance_of_rain"`
	WillItSnow       int       `json:"will_it_snow"`
	ChanceOfSnow     int       `json:"chance_of_snow"`
	WetbulbC         float64   `json:"wetbulb_c"`
	WetbulbF         float64   `json:"wetbulb_f"`
	ShortRad         float64   `json:"short_rad"`
	DiffRad          float64   `json:"diff_rad"`
	Dni              float64   `json:"dni"`
	Gti              float64   `json:"gti"`
}
