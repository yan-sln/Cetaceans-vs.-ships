package simulation

import (
	"server/internal/agents"
	"server/internal/environment"
	"testing"
)

func TestCalculerStatistiques(t *testing.T) {

	monde := &environment.World{
		Ships: []agents.Ship{
			{
				ID: 1, NumeroRoute: 1, EstArrive: true,
				DistanceParcourue: 100, TempsNavigation: 10,
			},
			{
				ID: 2, NumeroRoute: 2, EstArrive: true,
				DistanceParcourue: 50, TempsNavigation: 5,
			},
			{
				ID:                3,
				DistanceParcourue: 30, TempsNavigation: 3,
			},
		},
	}

	moteur := &Engine{
		Monde:   monde,
		Horloge: Clock{TempsEcoule: 12},
		Collisions: []Collision{
			{ProbabiliteMortalite: 0.5, Mortelle: true},
			{ProbabiliteMortalite: 0.25, Mortelle: false},
		},
	}

	stats := moteur.CalculerStatistiques()

	if stats.NombreCollisions != 2 || stats.NombreMorts != 1 {
		t.Error("Erreur dans les collisions ou les morts")
	}

	if stats.MortaliteEstimee != 0.75 {
		t.Error("Erreur dans la mortalite estimee")
	}

	if stats.DistanceTotale != 180 || stats.DistanceMoyenne != 60 {
		t.Error("Erreur dans les distances")
	}

	if stats.NombreTrajetsTermines != 2 ||
		stats.DureeMoyenneTrajets != 7.5 {
		t.Error("Erreur dans les durees des trajets")
	}
}

func TestStatistiquesSansNavires(t *testing.T) {
	moteur := &Engine{
		Monde: &environment.World{},
	}

	stats := moteur.CalculerStatistiques()

	if stats.DistanceMoyenne != 0 ||
		stats.DureeMoyenneTrajets != 0 {
		t.Error("Erreur lorsque le monde ne contient aucun navire")
	}
}
