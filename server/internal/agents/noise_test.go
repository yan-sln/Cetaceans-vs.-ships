package agents_test

import (
	"testing"

	"server/internal/agents"
	"server/internal/env"
)

// Un cétacé sensible à côté d'un cargo bruyant doit s'éloigner. Sans réaction
// au bruit, il reste à peu près au même endroit.
func TestWhaleFleesShipNoise(t *testing.T) {
	dist := func(react bool) (float64, int) {
		e, _ := monde(t)
		e.SetNoiseResponse(react)
		ship := env.Vec2{X: 20000, Y: 10000}
		e.AddBoat(env.BoatBody{ID: "cargo", Type: env.TypeCargo, Length: 200, Pos: ship, Heading: 0})
		w := agents.NewWhale("ziphius_01", "ziphius", e, env.Vec2{X: 20000, Y: 10800}, 3)
		for k := 0; k < 30; k++ { // 30 min, le cargo tourne sur place à 14 nœuds (source fixe)
			e.UpdateBoat("cargo", ship, 0, 14/1.94384, 14/1.94384)
			e.Resolve() // pour recalculer les sources de bruit
			w.Percept(e)
			w.Deliberate()
			w.Act(e)
		}
		b, _ := e.Whale("ziphius_01")
		return b.Pos.Dist(ship), w.Responses
	}
	dReact, n := dist(true)
	dCalm, n0 := dist(false)
	t.Logf("distance au cargo après 30 min : %.0f m avec réaction (%d fuite), %.0f m sans", dReact, n, dCalm)
	if n != 1 || n0 != 0 {
		t.Fatalf("fuites : %d avec réaction, %d sans", n, n0)
	}
	if dReact < 3000 || dReact < dCalm+1500 {
		t.Errorf("le cétacé devrait s'être éloigné : %.0f m (contre %.0f m sans réaction)", dReact, dCalm)
	}
}

// Un cachalot au repos (il ignore les navires) ne doit pas fuir.
func TestRestingSpermWhaleIgnoresNoise(t *testing.T) {
	e, _ := monde(t)
	ship := env.Vec2{X: 20000, Y: 10000}
	e.AddBoat(env.BoatBody{ID: "cargo", Type: env.TypeCargo, Length: 200, Pos: ship})
	w := agents.NewWhale("cachalot_01", "cachalot", e, env.Vec2{X: 20000, Y: 10100}, 3)
	w.MeanStateDuration = 1e12 // on bloque l'état
	for k := 0; k < 20; k++ {
		e.UpdateBoat("cargo", ship, 0, 14/1.94384, 14/1.94384)
		e.Resolve()
		w.Percept(e)
		w.ForceState("repos")
		w.Deliberate()
		w.Act(e)
	}
	if w.Responses != 0 {
		t.Errorf("cachalot au repos : %d fuites", w.Responses)
	}
}
