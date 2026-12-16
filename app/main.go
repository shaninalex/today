package main

import (
	"fmt"

	"github.com/shaninalex/today"
)

func main() {
	fmt.Println(today.Version)
	fmt.Println(today.Commit)
	fmt.Println(today.BuildDate)
}
