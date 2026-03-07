package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"f1database/internal/driver"
	"f1database/internal/store"
)

//go:embed spec/openapi.yaml
var specFS embed.FS

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>F1 Database API - Swagger UI</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
  <script>
    window.onload = function() {
      window.ui = SwaggerUIBundle({
        url: "/openapi.yaml",
        dom_id: '#swagger-ui',
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        layout: "StandaloneLayout"
      });
    };
  </script>
</body>
</html>
`

func main() {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	ctx := context.Background()
	st, err := store.New(ctx, uri)
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	if err := seedIfEmpty(ctx, st); err != nil {
		log.Printf("seed (ignored): %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/drivers", driversHandler(st))
	mux.HandleFunc("/openapi.yaml", openAPIHandler())
	mux.HandleFunc("/docs", docsHandler())
	mux.HandleFunc("/docs/", docsHandler())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("API listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

// seedIfEmpty loads seed/drivers.json into the DB if the collection is empty (e.g. first deploy).
func seedIfEmpty(ctx context.Context, st *store.Store) error {
	n, err := st.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	paths := []string{os.Getenv("SEED_FILE"), "seed/drivers.json", "/seed/drivers.json"}
	var data []byte
	var path string
	for _, p := range paths {
		if p == "" {
			continue
		}
		data, err = os.ReadFile(p)
		if err == nil {
			path = p
			break
		}
	}
	if path == "" || len(data) == 0 {
		return nil
	}
	var drivers []*driver.Driver
	if err := json.Unmarshal(data, &drivers); err != nil {
		return err
	}
	if len(drivers) == 0 {
		return nil
	}
	if err := st.SeedDrivers(ctx, drivers); err != nil {
		return err
	}
	log.Printf("Seed cargado: %d pilotos desde %s", len(drivers), path)
	return nil
}

func driversHandler(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// /drivers -> list, /drivers/alonso -> get by id
		path := r.URL.Path
		if len(path) == len("/drivers") && path == "/drivers" {
			listDrivers(st).ServeHTTP(w, r)
			return
		}
		if len(path) > len("/drivers/") && path[:len("/drivers/")] == "/drivers/" {
			id := path[len("/drivers/"):]
			getDriverByID(st, id).ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	}
}

func getDriverByID(st *store.Store, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		d, err := st.GetByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if d == nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(d)
	}
}

func listDrivers(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		opts := store.ListOptions{}
		if c := r.URL.Query().Get("country"); c != "" {
			opts.Country = c
		}
		opts.SortBy = r.URL.Query().Get("sortBy")
		if r.URL.Query().Get("desc") == "true" || r.URL.Query().Get("desc") == "1" {
			opts.Desc = true
		}
		if r.URL.Query().Get("championsOnly") == "true" || r.URL.Query().Get("championsOnly") == "1" {
			opts.ChampionsOnly = true
		}
		if l := r.URL.Query().Get("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil && n > 0 {
				opts.Limit = n
			}
		}
		if o := r.URL.Query().Get("offset"); o != "" {
			if n, err := strconv.Atoi(o); err == nil && n >= 0 {
				opts.Offset = n
			}
		}
		if opts.Limit <= 0 {
			opts.Limit = 100
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		list, err := st.List(ctx, opts)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	}
}

func openAPIHandler() http.HandlerFunc {
	data, err := specFS.ReadFile("spec/openapi.yaml")
	if err != nil {
		log.Fatalf("openapi spec: %v", err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/x-yaml")
		w.Write(data)
	}
}

func docsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(swaggerUIHTML))
	}
}
