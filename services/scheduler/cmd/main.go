package main
import (
	"log"
	"os"
	"time"
)
func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" { natsURL = "nats://localhost:4222" }
	log.Printf("[scheduler] ready. NATS=%s", natsURL)
	for { time.Sleep(30 * time.Second) }
}
