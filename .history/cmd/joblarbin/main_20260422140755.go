package main

import (
	"context"
	"log"
	"os"

	"joblarbin/internal/config"
	"joblarbin/internal/scraper"

	"github.com/jackc/pgx/v5"
)

func main() {
	cfgPath := os.Getenv("CANDIDAT_PATH")
	if cfgPath == "" {
		cfgPath = "CANDIDAT.json"
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	conn, err := pgx.Connect(context.Background(), cfg.Database.DSN)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer conn.Close(context.Background())

	if err := conn.Ping(context.Background()); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	log.Printf("Connected to database. Joblarbin starting for %s.", cfg.Candidate.Name)

	searcher := scraper.NewHelloWorkJobSearcher()
	postings, err := searcher.Search("golang", "Paris")
	if err != nil {
		log.Fatalf("hellowork search: %v", err)
	}

	log.Printf("Found %d postings", len(postings))
	for _, p := range postings {
		log.Printf("[%s] %s — %s (%s)", p.ExternalID, p.Title, p.Company, p.Location)
	}
}
