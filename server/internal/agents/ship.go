package agents

import (
	"math"
	"server/internal/geometry"
)

type Ship struct {
	ID        int
	Position  geometry.Position
	Speed     float64
	Direction float64
	Length    float64
	Width     float64
	Draft     float64

	NumeroRoute  int
	PointSuivant int
	EstArrive    bool

	// Informations sur le trajet.
	DistanceParcourue float64
	TempsNavigation   float64
}

// Deplacement simple en ligne droite.
func (navire *Ship) Move(pasTemps float64) {
	if pasTemps <= 0 || navire.Speed <= 0 {
		return
	}

	navire.Position = navire.Position.Move(
		navire.Speed, navire.Direction, pasTemps,
	)

	// On ajoute la distance et le temps de navigation.
	navire.DistanceParcourue += navire.Speed * pasTemps
	navire.TempsNavigation += pasTemps
}

// Deplacement du navire sur une route.
func (navire *Ship) SuivreRoute(pasTemps float64, points []geometry.Position) {
	if navire.EstArrive || navire.Speed <= 0 ||
		pasTemps <= 0 || len(points) == 0 {
		return
	}

	tempsRestant := pasTemps

	for tempsRestant > 0 && navire.PointSuivant < len(points) {
		cible := points[navire.PointSuivant]
		distance := navire.Position.Distance(cible)

		// Deja sur le point : on passe au suivant.
		if distance < 1e-9 {
			navire.Position = cible
			navire.PointSuivant++
			continue
		}

		navire.Direction = math.Atan2(
			cible.Y-navire.Position.Y,
			cible.X-navire.Position.X,
		)

		tempsNecessaire := distance / navire.Speed

		if tempsRestant >= tempsNecessaire {
			// Le navire atteint le prochain point.
			navire.Position = cible

			navire.DistanceParcourue += distance
			navire.TempsNavigation += tempsNecessaire

			tempsRestant -= tempsNecessaire
			navire.PointSuivant++

		} else {
			// Le navire avance, mais n'atteint pas encore le point.
			navire.Position = navire.Position.Move(
				navire.Speed, navire.Direction, tempsRestant,
			)

			navire.DistanceParcourue += navire.Speed * tempsRestant
			navire.TempsNavigation += tempsRestant

			tempsRestant = 0
		}
	}

	if navire.PointSuivant >= len(points) {
		navire.EstArrive = true
	}
}
