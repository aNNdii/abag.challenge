package main

import (
	"abag.challenge/cmd/AnalyticsAPI/controllers"
	"log"
	"net/http"
)

func main() {
	// Todo: Optional - Use and export third-party router

	es, err := controllers.NewExportController()
	if err != nil {
		log.Fatalf("Unable to create export controller. Error: %s", err)
		return
	}

	// Handle index request
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte(`Advanced Blockchain AG`))
		if err != nil {
			log.Printf("Unable to write to ResponseWriter. Error: %s", err)
		}
	})

	// Handle analytics request
	http.HandleFunc("/export/analytics", es.HandleExportAnalytics)

	// Try to start http server and listen to requests
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Printf("Unabel to start http server. Error: %s", err)
	}
}
