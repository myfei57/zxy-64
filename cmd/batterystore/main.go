package main

import (
	"flag"
	"log"
	"net/http"

	"batterystore/internal/console"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	webDir := flag.String("web-dir", "web", "web assets directory")
	dataDir := flag.String("data-dir", "data", "persistence directory")
	flag.Parse()

	controller, err := console.NewController(*webDir, *dataDir)
	if err != nil {
		log.Fatalf("init controller: %v", err)
	}
	log.Printf("batterystore listening on %s", *addr)
	if err := http.ListenAndServe(*addr, controller.Router()); err != nil {
		log.Fatalf("server: %v", err)
	}
}
