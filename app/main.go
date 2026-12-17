package main

import (
	"encoding/json"
	"os"

	"github.com/shaninalex/today/app/providers"
)

func main() {
	registry := providers.DefaultRegistry()
	data := registry.Traverse()

	f, _ := os.Create("./result.json")
	defer f.Close()

	j, err := json.MarshalIndent(data, "", "\t")
	f.Write(j)

	if err != nil {
		panic(err)
	}
}
