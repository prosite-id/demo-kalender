// Command app starts the calendar backend.
package main

import (
	"log"

	"github.com/prosite-id/demo-kalender/backend/config"
	"github.com/prosite-id/demo-kalender/backend/internal/app"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := app.Run(cfg); err != nil {
		log.Fatalf("app: %v", err)
	}
}
