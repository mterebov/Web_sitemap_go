package main

import (
	"log"

	"WEB_SITEMAP_GO/pkg/server"
)


func main() {
	err := server.StartServer()
	if err != nil {
		log.Fatal(err)
	}
}