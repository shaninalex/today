package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type TodayInHistory struct {
}

func NewTodayInHistory() *TodayInHistory {
	return &TodayInHistory{}
}

func (s *TodayInHistory) GetData(t time.Time) (any, error) {
	_, month, day := t.Date()
	url := fmt.Sprintf("https://history.muffinlabs.com/date/%d/%d", int(month), day)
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
