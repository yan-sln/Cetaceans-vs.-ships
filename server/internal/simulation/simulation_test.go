package simulation_test

import (
	"bytes"
	"fmt"
	"testing"

	"server/internal/agents"
	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

// Petite simulation : un ferry et un cargo sur la même ligne de 19 km entre
// deux ports, 20 cétacés, cellules de 1 km, densité partout pareille.
func run(seed int64, limitKn float64, steps int) (map[string]env.SpeciesStats, []env.BoatBody, string) {
	g := env.NewGrid(env.Vec2{}, 1000, 20, 10, 800)
	species := collision.CanarySpecies()
	for sp := range species {
		for i := 0; i < g.NX; i++ {
			for j := 0; j < g.NY; j++ {
				g.SetDensity(sp, env.Cell{I: i, J: j}, 1)
			}
		}
	}
	e := env.New(g, species, 30, seed)
	ligne := []env.Vec2{{X: 500, Y: 5000}, {X: 19500, Y: 5000}}
	routes := []env.Route{
		{Name: "pax_A_B", VesselType: env.TypePassager, From: "A", To: "B", FromKind: env.EndPort, ToKind: env.EndPort,
			TripsPerYear: 1000, Waypoints: ligne},
		{Name: "cargo_A_B", VesselType: env.TypeCargo, From: "A", To: "B", FromKind: env.EndPort, ToKind: env.EndPort,
			TripsPerYear: 1000, Waypoints: ligne},
	}
	agts := []simulation.Agent{
		agents.NewVesselOfType(env.TypePassager, "b1", e, routes, seed), // 18 à 30 nœuds
		agents.NewVesselOfType(env.TypeCargo, "b2", e, routes, seed),    // 12 à 16 nœuds
	}
	k := 0
	for _, sp := range e.SpeciesNames() {
		for n := 0; n < 5; n++ {
			pos := env.Vec2{X: 1000 + float64(k)*900, Y: 3000 + float64(n)*800}
			agts = append(agts, agents.NewWhale(fmt.Sprintf("%s_%d", sp, n), sp, e, pos, seed))
			k++
		}
	}
	var objs []env.Object
	if limitKn > 0 {
		objs = append(objs, env.RectZone("z", env.Vec2{}, env.Vec2{X: 20000, Y: 10000}, env.ZoneRule{SpeedMaxKn: limitKn}))
	}
	var logBuf bytes.Buffer
	simulation.NewSimulation(e, agts, objs,
		simulation.Config{MaxStep: steps, LogWriter: &logBuf}).Run()
	return e.Stats(), e.Boats(), logBuf.String()
}

func TestDeterministicWithGoroutines(t *testing.T) {
	s1, b1, log1 := run(3, 0, 2000)
	s2, b2, log2 := run(3, 0, 2000)
	if log1 != log2 {
		t.Fatal("même graine, journaux différents : l'ordonnancement des goroutines influence le résultat")
	}
	for sp := range s1 {
		if s1[sp] != s2[sp] {
			t.Fatalf("%s : stats différentes %+v / %+v", sp, s1[sp], s2[sp])
		}
	}
	if b1[0].Pos != b2[0].Pos {
		t.Fatal("positions des navires différentes")
	}
	var exp float64
	for _, s := range s1 {
		exp += s.ExpEncounters
	}
	if exp <= 0 {
		t.Fatal("aucune rencontre attendue : les agents ne se croisent pas ?")
	}
}

func TestSpeedLimitReducesExpectedDeaths(t *testing.T) {
	ref, bRef, _ := run(5, 0, 3000)
	slow, bSlow, _ := run(5, 10, 3000)
	sum := func(m map[string]env.SpeciesStats) (c, d float64) {
		for _, s := range m {
			c += s.ExpCollisions
			d += s.ExpDeaths
		}
		return
	}
	cR, dR := sum(ref)
	cS, dS := sum(slow)
	t.Logf("référence : E[coll]=%.3g E[morts]=%.3g | 10 nœuds : E[coll]=%.3g E[morts]=%.3g", cR, dR, cS, dS)
	if dS >= dR {
		t.Errorf("la limite de vitesse devrait réduire les morts attendues (%.3g ≥ %.3g)", dS, dR)
	}
	if bSlow[0].SlowTime <= 0 || bRef[0].SlowTime != 0 {
		t.Error("le temps passé ralenti devrait être compté uniquement avec limite")
	}
}
