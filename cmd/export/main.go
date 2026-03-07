package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"f1database/internal/store"
)

func main() {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	outPath := os.Getenv("SEED_OUTPUT")
	if outPath == "" {
		outPath = "seed/drivers.json"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	st, err := store.New(ctx, uri)
	if err != nil {
		log.Fatalf("conectar a MongoDB: %v", err)
	}

	list, err := st.List(ctx, store.ListOptions{Limit: 5000})
	if err != nil {
		log.Fatalf("listar pilotos: %v", err)
	}

	if err := os.MkdirAll("seed", 0755); err != nil {
		log.Fatalf("crear carpeta seed: %v", err)
	}

	f, err := os.Create(outPath)
	if err != nil {
		log.Fatalf("crear %s: %v", outPath, err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(list); err != nil {
		log.Fatalf("escribir JSON: %v", err)
	}

	log.Printf("Exportados %d pilotos a %s", len(list), outPath)
}
