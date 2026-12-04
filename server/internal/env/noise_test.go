package env

import (
	"math"
	"testing"
)

func TestSourceLevelSpeedScaling(t *testing.T) {
	p := NoiseProfiles[TypeCargo]
	ref := SourceLevel(TypeCargo, 0, p.RefKn/1.94384)
	if math.Abs(ref-p.SL) > 1e-9 {
		t.Fatalf("SL à la vitesse de référence = %.2f, attendu %.2f", ref, p.SL)
	}
	// vitesse x10 : +15,39 dB ; arrêté : pas de source
	if d := SourceLevel(TypeCargo, 0, 10*p.RefKn/1.94384) - ref; math.Abs(d-SpeedSlopeDB) > 1e-9 {
		t.Errorf("×10 en vitesse : %+.2f dB", d)
	}
	if !math.IsInf(SourceLevel(TypeCargo, 0, 0), -1) {
		t.Error("un navire à l'arrêt ne doit pas émettre")
	}
	// ralentir de 20 à 13 nœuds : -2,9 dB
	t.Logf("20 -> 13 nœuds : %+.1f dB", SourceLevel(TypePassager, 0, 13/1.94384)-SourceLevel(TypePassager, 0, 20/1.94384))
}

func TestNoiseAtOneShip(t *testing.T) {
	g := NewGrid(Vec2{}, 1000, 40, 40, 1000)
	e := New(g, nil, 60, 1)
	e.AddBoat(BoatBody{ID: "b", Type: TypeCargo, Pos: Vec2{X: 20000, Y: 20000}, Heading: 0, Speed: 14.4 / 1.94384})
	e.mu.Lock()
	e.boats["b"].SoundOffset = 0
	e.rebuildNoiseLocked()
	e.mu.Unlock()

	// à 1 km sur le côté : 175 - 18,6*3 = 119,2 dB (on néglige l'ambiant)
	rl, away := e.NoiseAt(Vec2{X: 20000, Y: 21000})
	if math.Abs(rl-119.2) > 0.1 {
		t.Errorf("RL à 1 km par le travers = %.2f dB, attendu 119,2", rl)
	}
	if away.Dist(Vec2{X: 0, Y: 1}) > 1e-9 {
		t.Errorf("direction de fuite %v, attendu (0, 1)", away)
	}
	// à 1 km devant : -12 dB à cause de l'ombre acoustique
	front, _ := e.NoiseAt(Vec2{X: 21000, Y: 20000})
	if math.Abs((rl-front)-BowNullDB) > 0.5 { // l'ambiant ajoute environ 0,3 dB devant
		t.Errorf("devant : %.1f dB, par le travers : %.1f dB", front, rl)
	}
	// loin de tout : bruit ambiant seul
	if amb, a := e.NoiseAt(Vec2{X: 1000, Y: 1000}); math.Abs(amb-AmbientDB) > 1e-9 || a.Norm() != 0 {
		t.Errorf("ambiant = %.2f dB, direction %v", amb, a)
	}
}
