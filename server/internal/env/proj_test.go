package env

import (
	"math"
	"testing"
)

// L'inverse UTM vers lon/lat doit retrouver les coordonnées de départ sur tout
// l'archipel (y compris El Hierro, à 3° du méridien central).
func TestUTMToLonLatRoundTrip(t *testing.T) {
	for _, c := range [][2]float64{{-18.16, 27.64}, {-16.73, 28.05}, {-15.43, 28.13}, {-13.42, 29.27}, {-13.0, 27.3}, {-18.6, 29.7}} {
		lon, lat := ToLonLat(LonLat(c[0], c[1]))
		// 1e-7 degré, environ 1 cm
		if math.Abs(lon-c[0]) > 1e-7 || math.Abs(lat-c[1]) > 1e-7 {
			t.Errorf("(%v, %v) -> (%.9f, %.9f)", c[0], c[1], lon, lat)
		}
	}
}

func TestGlobalSpeedLimit(t *testing.T) {
	e := New(NewGrid(Vec2{}, 1000, 10, 10, 1000), nil, 60, 1)
	z := RectZone("z", Vec2{}, Vec2{X: 5000, Y: 5000}, ZoneRule{SpeedMaxKn: 10})
	e.SetObjects([]Object{z})
	if kn, ok := e.SpeedLimitAt(Vec2{X: 8000, Y: 8000}, TypeCargo); ok {
		t.Fatalf("aucune limite attendue hors zone, %v", kn)
	}
	e.SetGlobalSpeedLimit(12)
	if kn, _ := e.SpeedLimitAt(Vec2{X: 8000, Y: 8000}, TypeCargo); kn != 12 {
		t.Fatalf("limite générale attendue (12), %v", kn)
	}
	if kn, _ := e.SpeedLimitAt(Vec2{X: 1000, Y: 1000}, TypeCargo); kn != 10 {
		t.Fatalf("la limite la plus stricte doit l'emporter (10), %v", kn)
	}
	e.SetGlobalSpeedLimit(0)
	if _, ok := e.SpeedLimitAt(Vec2{X: 8000, Y: 8000}, TypeCargo); ok {
		t.Fatal("0 doit lever la limite générale")
	}
}
