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
	key := os.Getenv("WEATHER_API_KEY")
	if key == "" {
		panic("WEATHER_API_KEY was not provided or empty") // TODO: remove panic
	}
	return &Weather{
		key: secure.Secret(key),
	}
}

func (s *Weather) GetData(q string) (any, error) {
	url := fmt.Sprintf("https://api.weatherapi.com/v1/current.json?key=%s&q=%s", s.key.Reveal(), q)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var result any
	if err = json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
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
	return utils.ReadJson[any]("./resources/response_examples/weather.json")
}
