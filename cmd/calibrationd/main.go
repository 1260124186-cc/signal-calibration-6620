package main

import (
	"log"
	"net/http"
	"os"

	"github.com/example/signal-calibration/internal/httpapi"
	"github.com/example/signal-calibration/internal/service"
)

func main() {
	addr := os.Getenv("CALIBRATION_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := &http.Server{
		Addr:    addr,
		Handler: httpapi.NewHandler(service.NewDemoService()),
	}
	log.Printf("signal calibration service listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
