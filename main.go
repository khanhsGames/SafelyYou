package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	csvPath := flag.String("csv", "devices.csv", "path to devices CSV")
	addr := flag.String("addr", "127.0.0.1:6733", "listen address (host:port)")
	flag.Parse()

	store, err := NewStoreFromCSV(*csvPath)
	if err != nil {
		log.Fatalf("load devices: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/", apiV1Handler(store))

	log.Printf("listening on http://%s (API base /api/v1)", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
