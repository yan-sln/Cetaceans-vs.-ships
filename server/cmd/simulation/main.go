package main

import (
	"context"
	"log"
	"math"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"server/internal/agents"
	"server/internal/api"
	"server/internal/environment"
	"server/internal/geometry"
	"server/internal/simulation"
)

func main() {
	config := simulation.Config{
		PasTemps: 0.1, // 10 pas par seconde
		Duree:    10,  // durée de démonstration : 10 secondes simulées
	}

	runtime, err := simulation.NewRuntime(newInitialWorld, config)
	if err != nil {
		log.Fatalf("Initialisation du moteur impossible : %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runtime.Run(ctx)

	address := os.Getenv("SIMULATION_ADDR")
	if address == "" {
		address = "127.0.0.1:8765"
	}

	apiServer := api.NewServer(runtime)
	httpServer := &http.Server{
		Addr:              address,
		Handler:           apiServer.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("Arrêt HTTP : %v", err)
		}
	}()

	log.Printf("Serveur de simulation en écoute sur http://%s", address)
	log.Printf("WebSocket disponible sur ws://%s/ws", address)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Serveur HTTP : %v", err)
	}
	log.Println("Serveur de simulation arrêté")
}

// Monde de démonstration conservé à partir de l'ancien main.go.
// Cette fonction sera remplacée plus tard par le chargement des vraies données.
func newInitialWorld() *environment.World {
	return &environment.World{
		Width:  1000,
		Height: 1000,
		Ships: []agents.Ship{
			{
				ID: 1, Position: geometry.Position{X: 100, Y: 500},
				Speed: 10, Length: 100, Width: 20, Draft: 5, NumeroRoute: 1,
			},
			{
				ID: 2, Position: geometry.Position{X: 450, Y: 500},
				Speed: 8, Length: 80, Width: 15, Draft: 4, NumeroRoute: 2,
			},
		},
		Cetaceans: []agents.Cetacean{
			{
				ID: 1, Species: "Cachalot", Position: geometry.Position{X: 500, Y: 500},
				Speed: 2, Direction: math.Pi, Alive: true,
				VitesseVerticale: 3, ProfondeurMax: 12,
			},
			{
				ID: 2, Species: "Dauphin", Position: geometry.Position{X: 750, Y: 800},
				Speed: 3, Depth: 10, Alive: true,
				VitesseVerticale: -2, ProfondeurMax: 20, VitesseRotation: 0.05,
			},
		},
		Zones: []environment.Zone{
			{ID: 1, Center: geometry.Position{X: 500, Y: 500}, Radius: 150},
		},
		Routes: []environment.Route{
			{
				ID:        1,
				Waypoints: []geometry.Position{{X: 100, Y: 500}, {X: 500, Y: 500}, {X: 900, Y: 500}},
			},
			{
				ID:        2,
				Waypoints: []geometry.Position{{X: 450, Y: 500}, {X: 450, Y: 540}, {X: 700, Y: 540}},
			},
		},
	}
}
