package widgets

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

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
		return s.Template(providers.WeatherData{}, errors.New("data provider not configured")).Render(ctx, w)
	}

	raw, err := s.provider.RequestData()
	if err != nil {
		return s.Template(providers.WeatherData{}, err).Render(ctx, w)
	}

	data, ok := raw.(providers.WeatherData)
	if !ok {
		return s.Template(providers.WeatherData{}, errors.New("invalid weather data format")).Render(ctx, w)
	}

	return s.Template(data, nil).Render(ctx, w)
}

func weatherIconURL(icon string) string {
	if strings.HasPrefix(icon, "//") {
		return "https:" + icon
	}
	return icon
}

func formatLocationSubtitle(loc providers.Location) string {
	parts := make([]string, 0, 2)
	if loc.Region != "" && loc.Region != loc.Name {
		parts = append(parts, loc.Region)
	}
	if loc.Country != "" {
		parts = append(parts, loc.Country)
	}
	return strings.Join(parts, ", ")
}

func formatTemp(temp float64) string {
	return fmt.Sprintf("%.1f°C", temp)
}

func formatWindDetail(c providers.Current) string {
	if c.GustKph > c.WindKph && c.WindDir != "" {
		return fmt.Sprintf("%s · gusts %.1f", c.WindDir, c.GustKph)
	}
	if c.GustKph > c.WindKph {
		return fmt.Sprintf("Gusts %.1f km/h", c.GustKph)
	}
	return c.WindDir
}

func formatUVLevel(uv float64) string {
	switch {
	case uv < 3:
		return "Low"
	case uv < 6:
		return "Moderate"
	case uv < 8:
		return "High"
	case uv < 11:
		return "Very high"
	default:
		return "Extreme"
	}
}

func formatLocalTime(raw string) string {
	t, err := time.Parse("2006-01-02 15:04", raw)
	if err != nil {
		return raw
	}
	return t.Format("Jan 2, 15:04")
}

func formatUpdatedTime(raw string) string {
	t, err := time.Parse("2006-01-02 15:04", raw)
	if err != nil {
		return raw
	}
	return t.Format("15:04")
}
