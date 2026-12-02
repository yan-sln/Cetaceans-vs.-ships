package simulation

import (
	"fmt"
	"math/rand"
	"server/internal/environment"
	"server/internal/geometry"
)

type State string

const (
	Pret    State = "ready"
	EnCours State = "running"
	EnPause State = "paused"
	Arrete  State = "stopped"
	Termine State = "finished"
)

type Engine struct {
	Monde         *environment.World
	Configuration Config
	Horloge       Clock
	Etat          State

	Collisions     []Collision
	contactsActifs map[paireAgents]bool

	generateur *rand.Rand

	vitessesInitiales []float64
}

// Cree un nouveau moteur.
func NewEngine(
	monde *environment.World,
	configuration Config,
) (*Engine, error) {

	if monde == nil {
		return nil, fmt.Errorf("le monde est manquant")
	}

	if erreur := configuration.Validate(); erreur != nil {
		return nil, erreur
	}

	// Verifie que les routes attribuees existent.
	for _, navire := range monde.Ships {
		if navire.NumeroRoute != 0 &&
			monde.TrouverRoute(navire.NumeroRoute) == nil {
			return nil, fmt.Errorf(
				"route %d introuvable pour le navire %d",
				navire.NumeroRoute, navire.ID)
		}
	}

	// Memorise la vitesse normale de chaque navire.
	vitessesInitiales := make([]float64, len(monde.Ships))

	for indice, navire := range monde.Ships {
		vitessesInitiales[indice] = navire.Speed
	}

	return &Engine{
		Monde:          monde,
		Configuration:  configuration,
		Etat:           Pret,
		contactsActifs: make(map[paireAgents]bool),

		generateur: rand.New(
			rand.NewSource(configuration.Graine),
		),
		vitessesInitiales: vitessesInitiales,
	}, nil
}

// Demarre le moteur.
func (moteur *Engine) Start() {
	if moteur.Etat == Pret {
		moteur.Etat = EnCours
	}
}

// Met le moteur en pause.
func (moteur *Engine) Pause() {
	if moteur.Etat == EnCours {
		moteur.Etat = EnPause
	}
}

// Reprend une simulation en pause.
func (moteur *Engine) Resume() {
	if moteur.Etat == EnPause {
		moteur.Etat = EnCours
	}
}

// Arrete le moteur.
func (moteur *Engine) Stop() {
	if moteur.Etat == Pret ||
		moteur.Etat == EnCours ||
		moteur.Etat == EnPause {
		moteur.Etat = Arrete
	}
}

// Fait avancer la simulation d'une iteration.
func (moteur *Engine) Step() bool {

	if moteur.Etat != EnCours {
		return false
	}

	tempsRestant := moteur.Configuration.Duree -
		moteur.Horloge.TempsEcoule

	pasTemps := moteur.Configuration.PasTemps

	if pasTemps > tempsRestant {
		pasTemps = tempsRestant
	}

	// Sauvegarde des positions avant deplacement.
	anciennesPositionsNavires := make(
		[]geometry.Position,
		len(moteur.Monde.Ships),
	)

	anciennesPositionsCetaces := make(
		[]geometry.Position,
		len(moteur.Monde.Cetaceans),
	)

	anciennesProfondeurs := make(
		[]float64,
		len(moteur.Monde.Cetaceans),
	)

	for i := range moteur.Monde.Ships {
		anciennesPositionsNavires[i] =
			moteur.Monde.Ships[i].Position
	}

	for i := range moteur.Monde.Cetaceans {
		anciennesPositionsCetaces[i] =
			moteur.Monde.Cetaceans[i].Position

		anciennesProfondeurs[i] =
			moteur.Monde.Cetaceans[i].Depth
	}

	// Deplacement des navires.
	// Deplacement des navires.
	for indice := range moteur.Monde.Ships {

		navire := &moteur.Monde.Ships[indice]

		// On choisit d'abord la vitesse du navire.
		moteur.appliquerRalentissement(indice)

		// Puis on effectue le deplacement.
		if navire.NumeroRoute == 0 {
			navire.Move(pasTemps)
		} else {
			route := moteur.Monde.TrouverRoute(navire.NumeroRoute)
			navire.SuivreRoute(pasTemps, route.Waypoints)
		}
	}

	// Deplacement des cetaces.
	for i := range moteur.Monde.Cetaceans {
		moteur.Monde.Cetaceans[i].Move(pasTemps)
	}

	// Detection des collisions.
	moteur.detecterCollisions(
		anciennesPositionsNavires,
		anciennesPositionsCetaces,
		anciennesProfondeurs,
		pasTemps,
	)

	// Mise a jour de l'horloge.
	moteur.Horloge.Advance(pasTemps)

	// Fin de simulation.
	if pasTemps == tempsRestant {
		moteur.Horloge.TempsEcoule =
			moteur.Configuration.Duree

		moteur.Etat = Termine
	}

	return true
}
