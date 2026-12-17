package providers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/shaninalex/today/app/platform/utils"
)

type Horoscope struct {
}

func NewHoroscope() *Horoscope {
	return &Horoscope{}
}

func (s *Horoscope) GetData() (any, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.cosmyday.com/content/daily", nil)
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

type HoroscopeProvider struct {
	p *Horoscope
}

func NewHoroscopeProvider(opt map[string]any) *HoroscopeProvider {
	return &HoroscopeProvider{
		p: NewHoroscope(),
	}
}
func (s *HoroscopeProvider) Name() string { return "horoscope" }
func (s *HoroscopeProvider) RequestData() (any, error) {
	// return s.p.GetData()
	return utils.ReadJson[any]("./resources/response_examples/horoscope.json")
}
