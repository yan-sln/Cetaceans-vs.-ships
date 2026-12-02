package simulation

import (
	"math"
	"server/internal/agents"
	"server/internal/geometry"
)

// Rayon fictif d'un cetace pour notre premier modele.
const rayonCetace = 2.0

// Informations enregistrees lors d'une collision.
type Collision struct {
	IDNavire      int
	IDCetace      int
	Temps         float64
	Position      geometry.Position
	VitesseNavire float64

	ProbabiliteMortalite float64
	Mortelle             bool
}

// Permet de reconnaitre un couple navire-cetace.
type paireAgents struct {
	indiceNavire int
	indiceCetace int
}

// Calcule la periode pendant laquelle deux agents sont proches.
// On etudie leurs deplacements entre le debut et la fin d'un pas.
func intervalleProximite(
	debutNavire, finNavire, debutCetace, finCetace geometry.Position,
	rayon float64,
) (float64, float64, bool) {

	positionX := debutNavire.X - debutCetace.X
	positionY := debutNavire.Y - debutCetace.Y

	mouvementX := (finNavire.X - debutNavire.X) -
		(finCetace.X - debutCetace.X)

	mouvementY := (finNavire.Y - debutNavire.Y) -
		(finCetace.Y - debutCetace.Y)

	a := mouvementX*mouvementX + mouvementY*mouvementY
	b := positionX*mouvementX + positionY*mouvementY
	c := positionX*positionX + positionY*positionY - rayon*rayon

	// Si la distance relative ne change pas.
	if a < 1e-12 {
		return 0, 1, c <= 0
	}

	discriminant := b*b - a*c

	if discriminant < 0 {
		return 0, 0, false
	}

	racine := math.Sqrt(discriminant)

	debut := math.Max(0, (-b-racine)/a)
	fin := math.Min(1, (-b+racine)/a)

	return debut, fin, debut <= fin
}

// Verifie si une collision est possible pendant un pas de temps.
func contactPendantPas(
	navire agents.Ship,
	cetace agents.Cetacean,
	debutNavire, debutCetace geometry.Position,
	profondeurAvant float64,
) (bool, float64) {

	if !cetace.Alive || navire.Length <= 0 ||
		navire.Width <= 0 || navire.Draft <= 0 {
		return false, 0
	}

	// Approximation de la coque par un cercle.
	rayon := math.Hypot(
		navire.Length/2,
		navire.Width/2,
	) + rayonCetace

	debut, fin, proche := intervalleProximite(
		debutNavire,
		navire.Position,
		debutCetace,
		cetace.Position,
		rayon,
	)

	if !proche {
		return false, 0
	}

	// Prise en compte de la profondeur du cetace.
	variationProfondeur := cetace.Depth - profondeurAvant

	if variationProfondeur == 0 {
		if profondeurAvant > navire.Draft {
			return false, 0
		}
	} else if variationProfondeur > 0 {
		fin = math.Min(
			fin,
			(navire.Draft-profondeurAvant)/variationProfondeur,
		)
	} else {
		debut = math.Max(
			debut,
			(navire.Draft-profondeurAvant)/variationProfondeur,
		)
	}

	return debut <= fin && debut <= 1 && fin >= 0, debut
}

// Recherche les collisions entre tous les navires et cetaces.
func (moteur *Engine) detecterCollisions(
	anciennesPositionsNavires []geometry.Position,
	anciennesPositionsCetaces []geometry.Position,
	anciennesProfondeurs []float64,
	pasTemps float64,
) {

	for i, navire := range moteur.Monde.Ships {
		for j := range moteur.Monde.Cetaceans {
			cetace := &moteur.Monde.Cetaceans[j]

			cle := paireAgents{
				indiceNavire: i,
				indiceCetace: j,
			}

			contact, proportion := contactPendantPas(
				navire,
				*cetace,
				anciennesPositionsNavires[i],
				anciennesPositionsCetaces[j],
				anciennesProfondeurs[j],
			)

			// Nouvelle collision : on enregistre l'evenement.
			if contact && !moteur.contactsActifs[cle] {

				origine := anciennesPositionsCetaces[j]

				position := geometry.Position{
					X: origine.X + proportion*
						(cetace.Position.X-origine.X),
					Y: origine.Y + proportion*
						(cetace.Position.Y-origine.Y),
				}

				moteur.Collisions = append(
					moteur.Collisions,
					Collision{
						IDNavire:      navire.ID,
						IDCetace:      cetace.ID,
						Temps:         moteur.Horloge.TempsEcoule + proportion*pasTemps,
						Position:      position,
						VitesseNavire: navire.Speed,
					},
				)
				// On applique la mortalite a la collision
				// qui vient d'etre enregistree.
				derniereCollision := &moteur.Collisions[len(moteur.Collisions)-1]

				moteur.appliquerMortalite(cetace, derniereCollision)
			}

			// On regarde si les agents restent en contact.
			rayon := math.Hypot(
				navire.Length/2,
				navire.Width/2,
			) + rayonCetace

			contactFinal := cetace.Alive &&
				navire.Length > 0 &&
				navire.Width > 0 &&
				navire.Draft > 0 &&
				cetace.Depth <= navire.Draft &&
				navire.Position.Distance(cetace.Position) <= rayon

			if contactFinal {
				moteur.contactsActifs[cle] = true
			} else {
				delete(moteur.contactsActifs, cle)
			}
		}
	}
}
