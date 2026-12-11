package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/yelaco/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	jwtSecret      string
	polkaKey       string
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("failed to load env: ", err)
	}

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("failed to open database: ", err)
	}
	dbQueries := database.New(db)

	const filepathRoot = "."
	const port = "8080"
	apiCfg := &apiConfig{
		fileserverHits: atomic.Int32{},
		db:             dbQueries,
		platform:       os.Getenv("PLATFORM"),
		jwtSecret:      os.Getenv("JWT_SECRET"),
		polkaKey:       os.Getenv("POLKA_KEY"),
	}

	mux := http.NewServeMux()
	fsHandler := apiCfg.middlewareMetricsInt(http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot))))
	mux.Handle("/app/", fsHandler)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("GET /api/healthz", handlerHealth)
	mux.HandleFunc("POST /api/users", apiCfg.handlerUsersCreate)
	mux.Handle(
		"PUT /api/users",
		apiCfg.middlewareAuthBearer(
			http.HandlerFunc(apiCfg.handlerUsersUpdate),
		),
	)
	mux.Handle(
		"POST /api/chirps",
		apiCfg.middlewareAuthBearer(
			http.HandlerFunc(apiCfg.handlerChirpsCreate),
		),
	)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerChirpsList)
	mux.HandleFunc("GET /api/chirps/{id}", apiCfg.handlerChirpsGetOne)
	mux.Handle(
		"DELETE /api/chirps/{id}",
		apiCfg.middlewareAuthBearer(
			http.HandlerFunc(apiCfg.handlerChirpsDelete),
		),
	)
	mux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)
	mux.Handle(
		"POST /api/polka/webhooks",
		apiCfg.middlewareAuthAPIKey(
			http.HandlerFunc(apiCfg.handlerPolkaWebhook),
		),
	)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving files from %s on port: %s", filepathRoot, port)
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
