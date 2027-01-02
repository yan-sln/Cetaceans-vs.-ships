package scenario

import (
	"slices"
	"testing"

	"server/internal/env"
)

func TestVariantesFerries(t *testing.T) {
	t.Chdir("../..")
	p := DefaultParams()
	grid, err := env.LoadESRIASCII(p.Bathy)
	if err != nil {
		t.Fatal(err)
	}
	routes, err := env.LoadRoutes(p.Routes)
	if err != nil {
		t.Fatal(err)
	}
	zones, err := env.LoadZones(p.Zones)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ajouterVariantes(routes, grid, zones)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(routes)+3 {
		t.Fatal("il manque des routes secondaires")
	}
	for k, base := range []string{"passager_02", "passager_03", "passager_05"} {
		i := slices.IndexFunc(routes, func(r env.Route) bool { return r.Name == base })
		alt := got[len(routes)+k]
		if alt.Name != "route_"+string("ABC"[k]) || alt.From != routes[i].From || alt.To != routes[i].To {
			t.Fatalf("mauvaise liaison pour %s", base)
		}
		if alt.TripsPerYear <= 0 || got[i].TripsPerYear != alt.TripsPerYear || 2*alt.TripsPerYear != routes[i].TripsPerYear {
			t.Fatalf("mauvaise répartition du trafic sur %s", base)
		}
		if alt.Length() == routes[i].Length() {
			t.Fatalf("trajet inchangé pour %s", base)
		}
	}
}
