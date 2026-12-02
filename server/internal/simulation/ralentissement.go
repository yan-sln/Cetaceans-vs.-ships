package simulation

// Applique la limitation de vitesse si le navire
// se trouve dans une zone sensible.
func (moteur *Engine) appliquerRalentissement(indice int) {

	navire := &moteur.Monde.Ships[indice]

	// On recupere la vitesse normale du navire.
	vitesse := moteur.vitessesInitiales[indice]

	// On limite la vitesse uniquement si necessaire.
	if moteur.Configuration.RalentissementActif &&
		moteur.Monde.IsInSensitiveZone(navire.Position) &&
		vitesse > moteur.Configuration.VitesseMaxZone {

		vitesse = moteur.Configuration.VitesseMaxZone
	}

	navire.Speed = vitesse
}
