// Serveur de simulation utilisé par le plugin QGIS : API REST pour les
// commandes et WebSocket pour les positions, collisions et indicateurs.
// Voir server/INTEGRATION_QGIS.md et contracts/openapi.yaml.
//
// On simule le scénario des Canaries (internal/scenario) à partir des données
// de data/, donc il faut lancer le serveur depuis server/.
//
//	go run ./cmd/simulation                          # juin, 30 jours, 10 pas/s
//	go run ./cmd/simulation -pas-par-seconde 50 -days 7 -seed 3
//	SIMULATION_ADDR=127.0.0.1:9000 go run ./cmd/simulation
package main

import (
	"context"
	"flag"
	"log"
	"math"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"server/internal/api"
	"server/internal/scenario"
	"server/internal/simulation"
)

func main() {
	p := scenario.DefaultParams()
	days := flag.Float64("days", 30, "durée simulée (jours) avant l'état « finished »")
	stepsPerSecond := flag.Float64("pas-par-seconde", 10, "pas de simulation (60 s simulées chacun) exécutés par seconde réelle")
	flag.Int64Var(&p.Seed, "seed", p.Seed, "graine aléatoire (même graine = même simulation)")
	flag.IntVar(&p.Mois, "mois", p.Mois, "mois simulé (1–12) : présence saisonnière du rorqual de Bryde")
	flag.Float64Var(&p.LimiteZMPV, "limite-zmpv", p.LimiteZMPV, "vitesse maximale (nœuds) dans la zone maritime particulièrement vulnérable (0 = aucune)")
	flag.BoolVar(&p.Bruit, "bruit", p.Bruit, "les cétacés fuient le bruit des navires")
	flag.Float64Var(&p.Trafic, "trafic", p.Trafic, "facteur de trafic hors bateaux d’observation (0.5 à 3)")
	flag.Float64Var(&p.Cetaces, "cetaces", p.Cetaces, "multiplicateur de population par espèce (0.5 à 3)")
	refreshMS := flag.Int("refresh-ms", 50, "intervalle entre deux envois vers QGIS (50, 250 ou 1000 ms)")
	flag.BoolVar(&p.Variantes, "variantes", false, "activer les trois routes secondaires des ferries")
	flag.Parse()
	if *refreshMS != 50 && *refreshMS != 250 && *refreshMS != 1000 {
		log.Fatal("-refresh-ms doit valoir 50, 250 ou 1000")
	}
	refresh := time.Duration(*refreshMS) * time.Millisecond
	if math.IsNaN(p.Cetaces) || p.Cetaces < 0.5 || p.Cetaces > 3 {
		log.Fatal("-cetaces doit être compris entre 0.5 et 3")
	}
	if math.IsNaN(p.Trafic) || p.Trafic < 0.5 || p.Trafic > 3 {
		log.Fatal("-trafic doit être compris entre 0.5 et 3")
	}
	if math.IsNaN(*stepsPerSecond) || math.IsInf(*stepsPerSecond, 0) ||
		*stepsPerSecond < simulation.MinStepsPerSecond || *stepsPerSecond > simulation.MaxStepsPerSecond {
		log.Fatalf("-pas-par-seconde doit être compris entre %.0f et %.0f (reçu %v)",
			simulation.MinStepsPerSecond, simulation.MaxStepsPerSecond, *stepsPerSecond)
	}
	p.Out = os.Stdout

	factory := func() (*simulation.World, error) {
		sc, err := scenario.Build(p)
		if err != nil {
			return nil, err
		}
		return &simulation.World{Env: sc.Env, Agents: sc.Agents, Objects: sc.Objects, Routes: sc.Routes}, nil
	}
	runtime, err := simulation.NewRuntime(factory, simulation.RuntimeConfig{
		MaxStep:                 int(*days * 86400 / p.Dt),
		StepsPerSecond:          *stepsPerSecond,
		PublishInterval:         refresh,
		CetaceanPublishInterval: max(refresh, 250*time.Millisecond),
	})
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
