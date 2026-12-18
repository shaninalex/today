package widgets

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/shaninalex/today/app/providers"
)

type WeatherWidget struct {
	provider *providers.WeatherProvider
}

var _ Widget = (*WeatherWidget)(nil)

func NewWeatherWidget() *WeatherWidget {
	return &WeatherWidget{}
}

func (s *WeatherWidget) Name() string { return "weather" }
func (s *WeatherWidget) SetDataProvider(p providers.Provider) {
	if pp, ok := p.(*providers.WeatherProvider); ok {
		s.provider = pp
	}
}
func (s *WeatherWidget) Render(ctx context.Context, w io.Writer) error {
	if s.provider == nil {
		return s.Template("", errors.New("data provider not configured")).Render(ctx, w)
	}

	data, err := s.provider.RequestData()
	dd, _ := json.Marshal(data)
	return s.Template(string(dd), err).Render(ctx, w)
}
