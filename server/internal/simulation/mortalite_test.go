package simulation

import (
	"server/internal/agents"
	"server/internal/environment"
	"server/internal/geometry"
	"testing"
)

func TestProbabiliteMortalite(t *testing.T) {
	cas := []struct {
		vitesse float64
		attendu float64
	}{
		{0, 0},
		{5, 0.25},
		{10, 0.5},
		{20, 1},
		{30, 1},
	}

	for _, test := range cas {
		resultat := probabiliteMortalite(test.vitesse)

		if resultat != test.attendu {
			t.Errorf(
				"Vitesse %.1f : resultat %.2f, attendu %.2f",
				test.vitesse, resultat, test.attendu,
			)
		}
	}
}

// Cree un monde simple avec un navire et un cetace.
func moteurPourMortalite(t *testing.T, vitesse float64) *Engine {
	t.Helper()

	monde := &environment.World{
		Ships: []agents.Ship{
			{
				ID:       1,
				Position: geometry.Position{X: 0, Y: 0},
				Speed:    vitesse,
				Length:   10,
				Width:    4,
				Draft:    3,
			},
		},
		Cetaceans: []agents.Cetacean{
			{
				ID:       2,
				Position: geometry.Position{X: 0, Y: 0},
				Depth:    1,
				Alive:    true,
			},
		},
	}

	moteur, erreur := NewEngine(monde, Config{
		PasTemps: 1,
		Duree:    2,
		Graine:   42,
	})

	if erreur != nil {
		t.Fatal(erreur)
	}

	return moteur
}

func TestCollisionMortelle(t *testing.T) {
	moteur := moteurPourMortalite(t, 20)
	moteur.Start()
	moteur.Step()

	if len(moteur.Collisions) != 1 {
		t.Fatal("Une collision etait attendue")
	}

	if !moteur.Collisions[0].Mortelle {
		t.Error("La collision devrait etre mortelle")
	}

	if moteur.Monde.Cetaceans[0].Alive {
		t.Error("Le cetace devrait etre mort")
	}

	if moteur.NombreMorts() != 1 {
		t.Error("Le compteur de morts est incorrect")
	}

	// Une seconde iteration ne doit pas rajouter
	// une collision avec le cetace mort.
	moteur.Step()

	if len(moteur.Collisions) != 1 {
		t.Error("Une collision a ete recomptee")
	}
}

func TestCollisionNonMortelle(t *testing.T) {
	moteur := moteurPourMortalite(t, 0)
	moteur.Start()
	moteur.Step()

	if len(moteur.Collisions) != 1 {
		t.Fatal("Une collision etait attendue")
	}

	if moteur.Collisions[0].Mortelle {
		t.Error("Cette collision ne devrait pas etre mortelle")
	}

	if !moteur.Monde.Cetaceans[0].Alive {
		t.Error("Le cetace devrait etre vivant")
	}
}

func TestGraineReproductible(t *testing.T) {
	moteur1 := moteurPourMortalite(t, 10)
	moteur2 := moteurPourMortalite(t, 10)

	moteur1.Start()
	moteur2.Start()

	moteur1.Step()
	moteur2.Step()

	resultat1 := moteur1.Collisions[0].Mortelle
	resultat2 := moteur2.Collisions[0].Mortelle

	if resultat1 != resultat2 {
		t.Error("Meme graine mais resultats differents")
	}
}
