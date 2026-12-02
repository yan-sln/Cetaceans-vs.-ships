package simulation

import (
	"fmt"
	"math"
)

type Config struct {
	PasTemps float64
	Duree    float64
	Graine   int64

	RalentissementActif bool
	VitesseMaxZone      float64
}

// Verifie que les parametres sont valides.
func (c Config) Validate() error {

	if c.PasTemps <= 0 || math.IsNaN(c.PasTemps) || math.IsInf(c.PasTemps, 0) {
		return fmt.Errorf("le pas de temps doit etre positif et fini")
	}

	if c.Duree <= 0 || math.IsNaN(c.Duree) || math.IsInf(c.Duree, 0) {
		return fmt.Errorf("la duree doit etre positive et finie")
	}

	// La limite doit etre valide si le ralentissement est actif.
	if c.RalentissementActif &&
		(c.VitesseMaxZone <= 0 ||
			math.IsNaN(c.VitesseMaxZone) ||
			math.IsInf(c.VitesseMaxZone, 0)) {
		return fmt.Errorf("la vitesse maximale en zone doit etre positive et finie")
	}

	return nil
}
