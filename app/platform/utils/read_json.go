package utils

import (
	"encoding/json"
	"os"
)

func ReadJson[T any](filePath string) (T, error) {
	var out T

	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return out, err
	}

	if err := json.Unmarshal(fileData, &out); err != nil {
		return out, err
	}

	return out, nil
}
