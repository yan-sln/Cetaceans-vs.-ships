package env

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRoutesAndReverse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.geojson")
	data := `{"type":"FeatureCollection","features":[
{"type":"Feature","properties":{"id":"passager_01","type":"passager","origine":"Los Cristianos","nature_origine":"port",
 "destination":"San Sebastián de La Gomera","nature_destination":"port","trajets_an":323,"longueur_km":39.5},
 "geometry":{"type":"LineString","coordinates":[[-16.719,28.0455],[-16.9,28.07],[-17.108,28.089]]}},
{"type":"Feature","properties":{"id":"cargo_01","type":"cargo","origine":"bord_1","nature_origine":"bord",
 "destination":"Las Palmas","nature_destination":"port","trajets_an":100,"longueur_km":10},
 "geometry":{"type":"LineString","coordinates":[[-15.0,28.5],[-15.41,28.14]]}}]}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	rs, err := LoadRoutes(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 2 || rs[0].VesselType != TypePassager || rs[0].TripsPerYear != 323 {
		t.Fatalf("lecture incorrecte : %+v", rs)
	}
	if d := rs[0].Waypoints[0].Dist(LonLat(-16.719, 28.0455)); d > 1e-6 {
		t.Errorf("premier point mal converti (%.3f m)", d)
	}
	if l := rs[0].Length(); l < 38000 || l > 42000 {
		t.Errorf("longueur %.0f m inattendue", l)
	}
	r := rs[1].Reversed()
	if r.From != "Las Palmas" || r.FromKind != EndPort || r.ToKind != EndBord || r.Waypoints[0] != rs[1].Waypoints[1] {
		t.Errorf("Reversed incorrect : %+v", r)
	}
	if rs[1].Waypoints[0] == r.Waypoints[0] {
		t.Error("Reversed ne doit pas modifier la route d'origine")
	}
	if got := RoutesOfType(rs, TypeCargo); len(got) != 1 || got[0].Name != "cargo_01" {
		t.Errorf("RoutesOfType : %+v", got)
	}
}
