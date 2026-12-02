package simulation

// Regroupe les resultats d'une simulation.
type Statistiques struct {
	TempsSimule      float64
	NombreNavires    int
	NombreCetaces    int
	NombreCollisions int
	NombreMorts      int

	MortaliteEstimee float64

	DistanceTotale  float64
	DistanceMoyenne float64

	NombreTrajetsTermines int
	DureeMoyenneTrajets   float64
}

// Calcule les statistiques a partir de l'etat du moteur.
func (moteur *Engine) CalculerStatistiques() Statistiques {

	stats := Statistiques{
		TempsSimule:      moteur.Horloge.TempsEcoule,
		NombreNavires:    len(moteur.Monde.Ships),
		NombreCetaces:    len(moteur.Monde.Cetaceans),
		NombreCollisions: len(moteur.Collisions),
	}

	// Statistiques des collisions.
	for _, collision := range moteur.Collisions {
		stats.MortaliteEstimee += collision.ProbabiliteMortalite

		if collision.Mortelle {
			stats.NombreMorts++
		}
	}

	// Statistiques des navires.
	for _, navire := range moteur.Monde.Ships {
		stats.DistanceTotale += navire.DistanceParcourue

		if navire.NumeroRoute != 0 && navire.EstArrive {
			stats.NombreTrajetsTermines++
			stats.DureeMoyenneTrajets += navire.TempsNavigation
		}
	}

	// Distance moyenne par navire.
	if stats.NombreNavires > 0 {
		stats.DistanceMoyenne =
			stats.DistanceTotale / float64(stats.NombreNavires)
	}

	// Duree moyenne des trajets termines uniquement.
	if stats.NombreTrajetsTermines > 0 {
		stats.DureeMoyenneTrajets /=
			float64(stats.NombreTrajetsTermines)
	}

	return stats
}
