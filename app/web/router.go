package web

import (
	"net/http"

	"github.com/shaninalex/today/app/providers"
	"github.com/shaninalex/today/app/web/views"
	"github.com/shaninalex/today/app/web/widgets"
)

func CreateRouter(providers *providers.Registry) *http.ServeMux {
	mux := http.NewServeMux()

	wr := widgets.DefaultWidgets(providers)
	mux.HandleFunc("GET /", HomePage(wr))

	return mux
}

func HomePage(wr *widgets.WidgetRegistry) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		views.Index(wr).Render(r.Context(), w)
	}
}
