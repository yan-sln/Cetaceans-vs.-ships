package simulation

import "server/internal/agents"

// Modele provisoire : la probabilite augmente avec la vitesse.
// Il faudra remplacer cette formule par un modele scientifique.
func probabiliteMortalite(vitesse float64) float64 {
	if vitesse <= 0 {
		return 0
	}

	if vitesse >= 20 {
		return 1
	}

	return vitesse / 20
}

// Determine si une collision entraine la mort du cetace.
func (moteur *Engine) appliquerMortalite(
	cetace *agents.Cetacean,
	collision *Collision,
) {
	probabilite := probabiliteMortalite(collision.VitesseNavire)

	// On garde la probabilite pour les statistiques.
	collision.ProbabiliteMortalite = probabilite

	// Tirage aleatoire entre 0 et 1.
	tirage := moteur.generateur.Float64()

	if tirage < probabilite {
		collision.Mortelle = true
		cetace.Alive = false
	}
}

// Compte les collisions mortelles enregistrees.
func (moteur *Engine) NombreMorts() int {
	nombre := 0

	for _, collision := range moteur.Collisions {
		if collision.Mortelle {
			nombre++
		}
	}

	return nombre
}
