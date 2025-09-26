package main
import (
	"log"
	"os"
	"time"
)
func main() {
	mailBase := os.Getenv("MAIL_API_BASE")
	if mailBase == "" { mailBase = "https://mail.edu.forestier.re/api" }
	log.Printf("[alerter] ready. MAIL_API_BASE=%s", mailBase)
	for { time.Sleep(30 * time.Second) }
}
