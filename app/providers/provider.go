package providers

import (
	"log"
	"sync"
)

type Provider interface {
	Name() string
	RequestData() (any, error)
}

type Registry struct {
	registry map[string]Provider
}

func NewRegistry() Registry {
	return Registry{
		registry: map[string]Provider{},
	}
}

func DefaultRegistry() Registry {
	r := NewRegistry()
	r.Add(NewWeatherProvider(map[string]any{}))
	r.Add(NewHoroscopeProvider(map[string]any{}))
	r.Add(NewTodayInHistoryProvider(map[string]any{}))
	return r
}

func (s *Registry) Add(p Provider) {
	s.registry[p.Name()] = p
}

func (s *Registry) Traverse() map[string]any {
	var wg sync.WaitGroup
	var m sync.Mutex
	result := map[string]any{}

	for _, p := range s.registry {
		wg.Add(1)
		go func(p Provider) {
			defer wg.Done()

			data, err := p.RequestData()
			if err != nil {
				log.Println(err)
				return
			}

			m.Lock()
			result[p.Name()] = data
			m.Unlock()
		}(p)
	}

	wg.Wait()
	return result
}
