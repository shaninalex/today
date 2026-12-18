package main

import (
	"net"
	"net/http"
	"time"

	"github.com/shaninalex/today/app/providers"
	"github.com/shaninalex/today/app/web"
)

func main() {
	registry := providers.DefaultRegistry()
	// 	data := registry.Traverse()
	//
	// 	f, _ := os.Create("./result.json")
	// 	defer f.Close()
	//
	// 	j, err := json.MarshalIndent(data, "", "\t")
	// 	f.Write(j)
	//
	// 	if err != nil {
	// 		panic(err)
	// 	}

	mux := web.CreateRouter(registry)
	srv := http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ln, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		panic(err)
	}

	if err := srv.Serve(ln); err != nil {
		panic(err)
	}
}
