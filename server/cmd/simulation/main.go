package main

import (
	"fmt"
	"math"
	"server/internal/agents"
	"server/internal/environment"
	"server/internal/geometry"
	"server/internal/simulation"
)

func main() {

	// Initialisation du monde maritime.
	monde := environment.World{
		Width:  1000,
		Height: 1000,

		Ships: []agents.Ship{
			{
				ID:          1,
				Position:    geometry.Position{X: 100, Y: 500},
				Speed:       10,
				Length:      100,
				Width:       20,
				Draft:       5,
				NumeroRoute: 1,
			},
			{
				ID:          2,
				Position:    geometry.Position{X: 450, Y: 500},
				Speed:       8,
				Length:      80,
				Width:       15,
				Draft:       4,
				NumeroRoute: 2,
			},
		},

		Cetaceans: []agents.Cetacean{
			{
				ID:               1,
				Species:          "Cachalot",
				Position:         geometry.Position{X: 500, Y: 500},
				Speed:            2,
				Direction:        math.Pi,
				Alive:            true,
				VitesseVerticale: 3,
				ProfondeurMax:    12,
			},
			{
				ID:               2,
				Species:          "Dauphin",
				Position:         geometry.Position{X: 750, Y: 800},
				Speed:            3,
				Depth:            10,
				Alive:            true,
				VitesseVerticale: -2,
				ProfondeurMax:    20,
				VitesseRotation:  0.05,
			},
			{
				ID:       3,
				Species:  "Cetace de test",
				Position: geometry.Position{X: 165, Y: 500},
				Speed:    0,
				Depth:    1,
				Alive:    true,
			},
		},

		Zones: []environment.Zone{
			{
				ID:     1,
				Center: geometry.Position{X: 500, Y: 500},
				Radius: 150,
			},
		},

		Routes: []environment.Route{
			{
				ID: 1,
				Waypoints: []geometry.Position{
					{X: 100, Y: 500},
					{X: 500, Y: 500},
					{X: 900, Y: 500},
				},
			},
			{
				ID: 2,
				Waypoints: []geometry.Position{
					{X: 450, Y: 500},
					{X: 450, Y: 540},
					{X: 700, Y: 540},
				},
			},
		},
	}

	// Configuration de la simulation.
	configuration := simulation.Config{
		PasTemps: 1,
		Duree:    10,
		Graine:   42,

		RalentissementActif: true,
		VitesseMaxZone:      5,
	}

	// Creation du moteur.
	moteur, erreur := simulation.NewEngine(&monde, configuration)

	if erreur != nil {
		fmt.Println(erreur)
		return
	}

	// Demarrage de la simulation.
	moteur.Start()

	// Boucle principale de simulation.
	for moteur.Step() {

		fmt.Printf("\nTemps : %.1f s | Iteration : %d\n",
			moteur.Horloge.TempsEcoule,
			moteur.Horloge.Iteration)

		// Affichage des navires.
		// Affichage des navires avec leur vitesse actuelle.
		for _, navire := range monde.Ships {
			fmt.Printf(
				"Navire %d : (%.1f, %.1f) | Vitesse : %.1f m/s\n",
				navire.ID,
				navire.Position.X,
				navire.Position.Y,
				navire.Speed,
			)
		}

		// Affichage des cetaces.
		for _, cetace := range monde.Cetaceans {
			fmt.Printf("Cetace %d : (%.1f, %.1f) | Profondeur : %.1f m\n",
				cetace.ID,
				cetace.Position.X,
				cetace.Position.Y,
				cetace.Depth)
		}
	}

	fmt.Println("\nEtat final :", moteur.Etat)

	// Calcul du bilan final.
	stats := moteur.CalculerStatistiques()

	fmt.Println("\n===== BILAN DE LA SIMULATION =====")

	fmt.Printf("Temps simule : %.1f s\n", stats.TempsSimule)
	fmt.Printf("Nombre de navires : %d\n", stats.NombreNavires)
	fmt.Printf("Nombre de cetaces : %d\n", stats.NombreCetaces)

	fmt.Printf("\nCollisions : %d\n", stats.NombreCollisions)
	fmt.Printf("Morts simules : %d\n", stats.NombreMorts)
	fmt.Printf("Mortalite estimee : %.2f\n", stats.MortaliteEstimee)

	fmt.Printf("\nDistance totale : %.1f m\n", stats.DistanceTotale)
	fmt.Printf("Distance moyenne : %.1f m\n", stats.DistanceMoyenne)
	fmt.Printf("Trajets termines : %d\n", stats.NombreTrajetsTermines)

	if stats.NombreTrajetsTermines > 0 {
		fmt.Printf(
			"Duree moyenne des trajets termines : %.2f s\n",
			stats.DureeMoyenneTrajets,
		)
	} else {
		fmt.Println("Aucun trajet termine pour le moment.")
	}

	// Details de chaque navire.
	fmt.Println("\n--- Navires ---")

	for _, navire := range monde.Ships {
		fmt.Printf(
			"Navire %d : %.1f m parcourus | %.2f s de navigation | Arrive : %t\n",
			navire.ID,
			navire.DistanceParcourue,
			navire.TempsNavigation,
			navire.EstArrive,
		)
	}

	// Details des collisions.
	fmt.Println("\n--- Collisions ---")

	for _, collision := range moteur.Collisions {
		fmt.Printf(
			"Navire %d / Cetace %d | %.2f s | Probabilite : %.0f %% | Mortelle : %t\n",
			collision.IDNavire,
			collision.IDCetace,
			collision.Temps,
			collision.ProbabiliteMortalite*100,
			collision.Mortelle,
		)
	}
}
