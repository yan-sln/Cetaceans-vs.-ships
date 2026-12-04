package agents_test

import (
	"testing"

	"server/internal/agents"
	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

// Un bateau d'observation part à l'heure, trouve un cétacé immobile, l'observe
// en respectant les règles (au moins 60 m, 4 nœuds max à moins de 300 m,
// 30 min max) puis rentre au port.
func TestWhaleWatchingFollowsRules(t *testing.T) {
	e, _ := monde(t)
	port := env.Port{Name: "A", Pos: env.Vec2{X: 2000, Y: 10000}}
	whale := env.Vec2{X: 7000, Y: 10500}
	e.AddWhale(env.WhaleBody{ID: "globicephale_01", Species: "globicephale", Length: 5, Pos: whale, Alive: true})
	p := agents.Observation
	p.Departures = []float64{1} // départ à 1 h
	p.PDepart, p.PDetect = 1, 1
	b := agents.NewWhaleWatchingBoat("observation_01", e, port, p, 5)

	seen := map[string]bool{}
	watch := 0.0
	for k := 0; k < 8*60; k++ { // 8 h, pas de 60 s
		b.Percept(e)
		b.Deliberate()
		b.Act(e)
		e.Resolve()
		seen[b.State()] = true
		body, _ := e.Boat("observation_01")
		d := body.Pos.Dist(whale)
		if b.State() == "observation" {
			watch += e.Dt
		}
		if d < p.MinDist {
			t.Fatalf("pas %d : bateau à %.0f m du cétacé (< %.0f m)", k, d, p.MinDist)
		}
		if d < p.ApproachDist && body.Speed*collision.MsToKnots > p.ObsKn+1e-9 {
			t.Fatalf("pas %d : %.1f nœuds à %.0f m du cétacé", k, body.Speed*collision.MsToKnots, d)
		}
	}
	for _, st := range []string{"à quai", "recherche", "approche", "observation", "retour"} {
		if !seen[st] {
			t.Errorf("phase %q jamais atteinte (vues : %v)", st, seen)
		}
	}
	if watch > p.MaxWatch+60 {
		t.Errorf("observation de %.0f min (> %.0f)", watch/60, p.MaxWatch/60)
	}
	if b.Sightings != 1 {
		t.Errorf("le même animal doit être observé une seule fois par sortie : %d observations", b.Sightings)
	}
	if body, _ := e.Boat("observation_01"); body.Pos.Dist(port.Pos) > 1500 || b.State() != "à quai" {
		t.Errorf("le bateau devrait être rentré : %s à %.0f m du port", b.State(), body.Pos.Dist(port.Pos))
	}
}

// Les petits bateaux sans AIS suivent les routes de pêche, près de la côte.
func TestSmallBoatsUseFishingRoutes(t *testing.T) {
	e, routes := monde(t)
	var agts []simulation.Agent
	for _, id := range []string{"petit_01", "petit_02", "petit_03"} {
		agts = append(agts, agents.NewVesselOfType(env.TypePetit, id, e, routes, 2))
	}
	simulation.NewSimulation(e, agts, nil, simulation.Config{MaxStep: 3 * 1440}).Run()
	for _, a := range agts {
		f := a.(*agents.FishingBoat)
		if f.VesselType() != env.TypePetit {
			t.Errorf("%s : type %q", a.ID(), f.VesselType())
		}
		for name := range f.RoutesTaken() {
			if name != "peche_C_zone" {
				t.Errorf("%s a emprunté %s", a.ID(), name)
			}
		}
		body, _ := e.Boat(a.ID())
		if body.Class != collision.ClassS {
			t.Errorf("%s : classe %v, attendu S (< 12,2 m)", a.ID(), body.Class)
		}
	}
}
