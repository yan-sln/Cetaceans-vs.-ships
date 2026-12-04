package agents_test

import (
	"fmt"
	"testing"

	"server/internal/agents"
	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

// Monde de 40 x 20 km, que de la mer, avec des routes de trois types.
func monde(t *testing.T) (*env.Environment, []env.Route) {
	t.Helper()
	g := env.NewGrid(env.Vec2{}, 1000, 40, 20, 1000)
	e := env.New(g, collision.CanarySpecies(), 60, 1)
	P := func(x, y float64) env.Vec2 { return env.Vec2{X: x * 1000, Y: y * 1000} }
	routes := []env.Route{
		{Name: "pax_A_B", VesselType: env.TypePassager, From: "A", To: "B", FromKind: env.EndPort, ToKind: env.EndPort,
			TripsPerYear: 3000, Waypoints: []env.Vec2{P(2, 10), P(20, 12), P(38, 10)}},
		{Name: "pax_A_C", VesselType: env.TypePassager, From: "A", To: "C", FromKind: env.EndPort, ToKind: env.EndPort,
			TripsPerYear: 500, Waypoints: []env.Vec2{P(2, 10), P(10, 18)}},
		{Name: "cargo_transit", VesselType: env.TypeCargo, From: "bord_1", To: "bord_2", FromKind: env.EndBord, ToKind: env.EndBord,
			TripsPerYear: 800, Waypoints: []env.Vec2{P(0.5, 1), P(39.5, 19)}},
		{Name: "cargo_B", VesselType: env.TypeCargo, From: "bord_1", To: "B", FromKind: env.EndBord, ToKind: env.EndPort,
			TripsPerYear: 200, Waypoints: []env.Vec2{P(0.5, 1), P(38, 10)}},
		{Name: "peche_C_zone", VesselType: env.TypePeche, From: "C", To: "zone_1", FromKind: env.EndPort, ToKind: env.EndZone,
			TripsPerYear: 300, Waypoints: []env.Vec2{P(10, 18), P(25, 5)}},
	}
	return e, routes
}

func TestVesselsFollowOnlyTheirRoutes(t *testing.T) {
	e, routes := monde(t)
	typeOf := map[string]string{}
	for _, r := range routes {
		typeOf[r.Name] = r.VesselType
	}
	var agts []simulation.Agent
	for _, vt := range []string{env.TypePassager, env.TypeCargo, env.TypePeche} {
		for k := 0; k < 3; k++ {
			agts = append(agts, agents.NewVesselOfType(vt, fmt.Sprintf("%s_%d", vt, k), e, routes, 7))
		}
	}
	simulation.NewSimulation(e, agts, nil, simulation.Config{MaxStep: 4 * 1440}).Run() // 4 jours

	type withTaken interface {
		RoutesTaken() map[string]int
		VesselType() string
	}
	for _, a := range agts {
		v := a.(withTaken)
		total := 0
		for name, n := range v.RoutesTaken() {
			total += n
			if typeOf[name] != v.VesselType() {
				t.Errorf("%s (%s) a emprunté %s, route de type %s", a.ID(), v.VesselType(), name, typeOf[name])
			}
		}
		if total < 2 {
			t.Errorf("%s n'a jamais changé de route en 4 jours (%d)", a.ID(), total)
		}
	}
	for _, b := range e.Boats() {
		if b.Distance <= 0 {
			t.Errorf("%s n'a pas bougé", b.ID)
		}
	}
}

func TestFishingBoatFishesAndReturns(t *testing.T) {
	e, routes := monde(t)
	f := agents.NewFishingBoat("peche_test", e, routes, 3)
	f.Profile.PortDwell, f.Profile.FishingTime = 1800, 3600
	// Pas par pas, sans goroutines, pour regarder les états un par un.
	seen := map[string]bool{}
	for k := 0; k < 3*1440; k++ {
		f.Percept(e)
		f.Deliberate()
		f.Act(e)
		e.Resolve()
		st, _ := f.State()
		seen[st] = true
	}
	for _, st := range []string{"en route", "en pêche", "à quai"} {
		if !seen[st] {
			t.Errorf("état %q jamais atteint en 3 jours (vus : %v)", st, seen)
		}
	}
	if f.RoutesTaken()["peche_C_zone"] < 3 {
		t.Errorf("le pêcheur devrait faire plusieurs sorties : %v", f.RoutesTaken())
	}
}

func TestFleetSizeLittle(t *testing.T) {
	_, routes := monde(t)
	// passager : 3000 trajets de 36,2 km et 500 de 11,3 km à 24 nœuds, 45 min à quai
	p := agents.Profiles[env.TypePassager]
	v := 24 / collision.MsToKnots
	want := (3000*(routes[0].Length()/v+p.PortDwell) + 500*(routes[1].Length()/v+p.PortDwell)) / (365 * 86400)
	if got := agents.FleetSize(p, routes); got < want*0.999 || got > want*1.001 {
		t.Errorf("FleetSize = %.3f, attendu %.3f", got, want)
	}
}

// Les pêcheurs ne doivent pas choisir un lieu de pêche dans une réserve intégrale.
func TestFishingAvoidsNoFishingZones(t *testing.T) {
	e, routes := monde(t)
	// La route de pêche va de x = 10 à 25 km, avec un arrêt entre 30 et 100 % (x >= 14,5 km).
	// Pêche interdite entre x = 14 et 19 km, donc l'arrêt doit être après 60 % de la route.
	reserve := env.RectZone("réserve intégrale", env.Vec2{X: 14000, Y: 0}, env.Vec2{X: 19000, Y: 20000},
		env.ZoneRule{Types: []string{env.TypePeche}, NoFishing: true})
	e.SetObjects([]env.Object{reserve})
	for k := 0; k < 40; k++ {
		f := agents.NewFishingBoat(fmt.Sprintf("p%d", k), e, routes, int64(k))
		if s := f.FishingSpot(); reserve.Contains(s) {
			t.Fatalf("%s pêche dans la réserve intégrale en %v", f.ID(), s)
		}
	}
}
