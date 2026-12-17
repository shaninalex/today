package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/shaninalex/today/app/platform/secure"
)

type Weather struct {
	key secure.Secret
}

func NewWeather() *Weather {
	key := os.Getenv("WEATHER_API_KEY")
	if key == "" {
		panic("WEATHER_API_KEY was not provided or empty")
	}
	return &Weather{
		key: secure.Secret(key),
	}
}

func (s *Weather) GetData(q string) (any, error) {
	// current := "49.4105227,26.9128588"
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
