package main
import (
	"fmt"
	"log"
	"net/http"
	"os"
)
func main() {
	port := os.Getenv("TIMETABLE_API_PORT")
	if port == "" { port = "8082" }
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok","service":"timetable-api"}`))
	})
	log.Printf("[timetable-api] listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), mux))
}
