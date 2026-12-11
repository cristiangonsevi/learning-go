package main

import (
	"fmt"

	"url-shortener/url_shortener_new/internal/config"
)

func main() {
	cfg := config.Load()
	fmt.Println("Hello World!!!", cfg)
}
