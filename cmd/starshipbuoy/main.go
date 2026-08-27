package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"starshipbuoy/internal/app"
)

func main() {
	if os.Getenv("BENZHI_CONTAINER_MODE") == "1" && len(os.Args) == 1 {
		mux := http.NewServeMux()
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		})
		server := &http.Server{
			Addr:              ":8080",
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		}
		log.Printf("starship buoy container service listening on %s", server.Addr)
		log.Fatal(server.ListenAndServe())
	}
	app.Main()
}
