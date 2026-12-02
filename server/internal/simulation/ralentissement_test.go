package simulation

import (
	"server/internal/agents"
	"server/internal/environment"
	"server/internal/geometry"
	"testing"
)

// Cree un petit moteur pour tester le ralentissement.
func moteurTestRalentissement(
	t *testing.T,
	vitesse float64,
	actif bool,
	limite float64,
) *Engine {

	t.Helper()

	monde := &environment.World{
		Ships: []agents.Ship{
			{
				ID:       1,
				Position: geometry.Position{X: 0, Y: 0},
				Speed:    vitesse,
			},
		},
		Zones: []environment.Zone{
			{
				ID:     1,
				Center: geometry.Position{X: 0, Y: 0},
				Radius: 5,
			},
		},
	}

	moteur, erreur := NewEngine(monde, Config{
		PasTemps:            1,
		Duree:               5,
		RalentissementActif: actif,
		VitesseMaxZone:      limite,
	})

	if erreur != nil {
		t.Fatal(erreur)
	}

	return moteur
}

// Le navire doit ralentir a l'interieur de la zone.
func TestRalentissementDansZone(t *testing.T) {
	moteur := moteurTestRalentissement(t, 10, true, 2)

	moteur.Start()
	moteur.Step()

	navire := moteur.Monde.Ships[0]

	if navire.Speed != 2 || navire.Position.X != 2 ||
		navire.DistanceParcourue != 2 {
		t.Errorf("Ralentissement incorrect : %+v", navire)
	}
}

// En sortant de la zone, le navire retrouve sa vitesse.
func TestRalentissementSortieZone(t *testing.T) {
	moteur := moteurTestRalentissement(t, 10, true, 2)

	moteur.Start()

	// Apres trois secondes, le navire est a X = 6.
	// Il se retrouve alors hors de la zone.
	for i := 0; i < 4; i++ {
		moteur.Step()
	}

	navire := moteur.Monde.Ships[0]

	if navire.Speed != 10 || navire.Position.X != 16 {
		t.Errorf("Retour vitesse normale incorrect : %+v", navire)
	}
}

// Ne pas accelerer un navire deja plus lent que la limite.
func TestRalentissementPasAcceleration(t *testing.T) {
	moteur := moteurTestRalentissement(t, 1, true, 2)

	moteur.Start()
	moteur.Step()

	navire := moteur.Monde.Ships[0]

	if navire.Speed != 1 || navire.Position.X != 1 {
		t.Error("Le ralentissement a accelere le navire")
	}
}

// La strategie doit pouvoir etre desactivee.
func TestRalentissementInactif(t *testing.T) {
	moteur := moteurTestRalentissement(t, 10, false, 2)

	moteur.Start()
	moteur.Step()

	navire := moteur.Monde.Ships[0]

	if navire.Speed != 10 || navire.Position.X != 10 {
		t.Error("Ralentissement applique alors qu'il est desactive")
	}
}

// Verifie le fonctionnement avec un navire qui suit une route.
func TestRalentissementSurRoute(t *testing.T) {
	monde := &environment.World{
		Ships: []agents.Ship{
			{ID: 1, Speed: 10, NumeroRoute: 1},
		},
		Routes: []environment.Route{
			{
				ID: 1,
				Waypoints: []geometry.Position{
					{X: 0, Y: 0},
					{X: 20, Y: 0},
				},
			},
		},
		Zones: []environment.Zone{
			{
				ID:     1,
				Center: geometry.Position{X: 0, Y: 0},
				Radius: 10,
			},
		},
	}

	moteur, erreur := NewEngine(monde, Config{
		PasTemps:            1,
		Duree:               4,
		RalentissementActif: true,
		VitesseMaxZone:      4,
	})

	if erreur != nil {
		t.Fatal(erreur)
	}

	moteur.Start()
	moteur.Step()

	navire := monde.Ships[0]

	if navire.Position.X != 4 ||
		navire.DistanceParcourue != 4 ||
		navire.TempsNavigation != 1 {
		t.Errorf("Deplacement sur route incorrect : %+v", navire)
	}
}

// Une vitesse limite invalide doit etre refusee.
func TestConfigurationRalentissementInvalide(t *testing.T) {
	_, erreur := NewEngine(&environment.World{}, Config{
		PasTemps:            1,
		Duree:               1,
		RalentissementActif: true,
		VitesseMaxZone:      0,
	})

	if erreur == nil {
		t.Error("Une limite de vitesse nulle doit etre refusee")
	}
}
