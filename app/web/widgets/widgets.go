package widgets

import (
	"context"
	"io"
	"log"

	"github.com/shaninalex/today/app/providers"
)

type Widget interface {
	Name() string

	// Render - for rendering templ template
	Render(ctx context.Context, w io.Writer) error

	SetDataProvider(p providers.Provider)
}

type WidgetRegistry struct {
	widgets map[string]Widget
}

func (s *WidgetRegistry) Add(widget Widget) {
	s.widgets[widget.Name()] = widget
}

func (s *WidgetRegistry) Widgets() []Widget {
	l := make([]Widget, 0, len(s.widgets))
	for _, w := range s.widgets {
		l = append(l, w)
	}
	return l
}

func DefaultWidgets(providers *providers.Registry) *WidgetRegistry {
	wr := &WidgetRegistry{
		widgets: make(map[string]Widget),
	}

	ww := NewWeatherWidget()
	if p, err := providers.Get(ww.Name()); err != nil {
		log.Println(err)
	} else {
		ww.SetDataProvider(p)
	}

	wr.Add(ww)
	return wr
}
