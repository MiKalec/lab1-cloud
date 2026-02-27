package main

import (
	"log"
	"net/http"
	"os"

	"github.com/MiKalec/lab1-cloud/internal/handler"
	"github.com/MiKalec/lab1-cloud/internal/viacep"
	"github.com/MiKalec/lab1-cloud/internal/weatherapi"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // carrega .env se existir (ignora erro se não existir)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		apiKey = "424fe14fb5f14623908213427262702"
	}

	viaCEP := viacep.NewClient()
	weatherAPI := weatherapi.NewClient(apiKey)
	weatherHandler := handler.NewWeatherHandler(viaCEP, weatherAPI)

	mux := http.NewServeMux()
	mux.Handle("/", weatherHandler)

	addr := ":" + port
	log.Printf("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
