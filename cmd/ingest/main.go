package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"f1database/internal/driver"
	"f1database/internal/f1api"
	"f1database/internal/store"
)

func main() {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	ctx := context.Background()
	var st *store.Store
	for attempt := 0; attempt < 10; attempt++ {
		var err error
		st, err = store.New(ctx, uri)
		if err == nil {
			break
		}
		log.Printf("MongoDB connection attempt %d/10: %v", attempt+1, err)
		if attempt == 9 {
			log.Fatalf("No se pudo conectar a MongoDB en %s. Comprueba que el contenedor esté arriba: docker compose up -d mongodb", uri)
		}
		time.Sleep(2 * time.Second)
	}
	log.Println("Conectado a MongoDB.")

	cacheDir := os.Getenv("F1API_CACHE_DIR")
	if cacheDir == "" {
		cacheDir = "f1api_cache"
	}
	// Pausa entre peticiones a la API (solo cuando no hay caché).
	client := f1api.NewClient(400 * time.Millisecond)
	client.CacheDir = cacheDir
	client.Log = func(msg string, u string) {
		log.Printf("[API] %s: %s", msg, u)
	}
	log.Printf("Caché de API: %s (las respuestas se guardan aquí para no repetir peticiones)", cacheDir)

	log.Println("--- Fase 1: Temporadas ---")
	seasons, err := client.AllSeasons()
	if err != nil {
		log.Fatalf("Error al obtener temporadas: %v", err)
	}
	if len(seasons) == 0 {
		log.Fatal("No se encontraron temporadas en la API.")
	}
	log.Printf("  Temporadas: %d (desde %d hasta %d)", len(seasons), seasons[0], seasons[len(seasons)-1])

	log.Println("--- Fase 2: Campeones por temporada ---")
	winners, err := client.ChampionshipWinners(seasons)
	if err != nil {
		log.Fatalf("Error al obtener campeones: %v", err)
	}
	log.Printf("  Campeones obtenidos: %d temporadas", len(winners))

	log.Println("--- Fase 3: Lista de pilotos (por temporada) ---")
	driverYears, driverInfo, err := client.DriverYears(seasons)
	if err != nil {
		log.Fatalf("Error al obtener pilotos por temporada: %v", err)
	}
	totalDrivers := len(driverYears)
	log.Printf("  Pilotos únicos: %d", totalDrivers)

	log.Println("--- Fase 4: Resultados por piloto y carga en MongoDB ---")
	usedIDs := make(map[string]bool)
	count := 0
	driverIndex := 0
	for driverID, years := range driverYears {
		driverIndex++
		info := driverInfo[driverID]
		yearResponses := make(map[int]*f1api.DriverYearResponse)
		var lastErr error
		for _, year := range years {
			resp, err := client.DriverYearResultsAll(year, driverID)
			if err != nil {
				lastErr = err
				continue
			}
			yearResponses[year] = resp
		}
		if len(yearResponses) == 0 && lastErr != nil {
			log.Printf("  [%d/%d] %s: 0/%d temporadas obtenidas (último error: %v)", driverIndex, totalDrivers, driverID, len(years), lastErr)
		} else {
			log.Printf("  [%d/%d] %s: %d/%d temporadas obtenidas", driverIndex, totalDrivers, driverID, len(yearResponses), len(years))
		}
		firstTeam, lastTeam, races, wins, podiums, debutYear := f1api.CareerStats(years, yearResponses)
		if races == 0 {
			continue
		}
		championships := 0
		for _, champID := range winners {
			if champID == driverID {
				championships++
			}
		}
		id := driver.NormalizeID(info.Surname)
		if id == "" {
			id = driverID
		}
		if usedIDs[id] {
			id = id + "_" + strconv.Itoa(debutYear)
		}
		usedIDs[id] = true
		doc := &driver.Driver{
			ID:            id,
			Name:          info.Name + " " + info.Surname,
			FirstTeam:     firstTeam,
			LastTeam:      lastTeam,
			Country:       info.Nationality,
			Number:        info.Number,
			DebutYear:     debutYear,
			Championships: championships,
			Races:         races,
			RaceWins:      wins,
			Podiums:       podiums,
		}
		if err := st.UpsertDriver(ctx, doc); err != nil {
			log.Printf("  WARN upsert %s: %v", id, err)
			continue
		}
		count++
		log.Printf("  Ingestado: %s -> %s (carreras=%d, wins=%d) [total en BD: %d]", driverID, id, races, wins, count)
	}
	log.Printf("--- Fin. Ingestados %d pilotos en MongoDB. ---", count)
	fmt.Println(count)
}
