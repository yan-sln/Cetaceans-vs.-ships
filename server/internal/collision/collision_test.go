package collision

import (
	"math"
	"math/rand"
	"testing"
)

func TestJIntegral(t *testing.T) {
	if math.Abs(jIntegral(0)-1) > 1e-9 {
		t.Fatalf("J(0) doit valoir 1, obtenu %v", jIntegral(0))
	}
	// J(1) = 4*sqrt(2)/(2*pi), environ 0.9003
	if math.Abs(jIntegral(1)-4*math.Sqrt2/(2*math.Pi)) > 1e-3 {
		t.Fatalf("J(1) inattendu : %v", jIntegral(1))
	}
}

func TestAvoidProbabilityMatchesMonteCarlo(t *testing.T) {
	sp := RightWhaleDefaults()
	rng := rand.New(rand.NewSource(7))
	for _, kn := range []float64{10, 20, 30} {
		for _, c := range []SizeClass{ClassL, ClassXL} {
			vb := kn / MsToKnots
			ok, n := 0, 200000
			for i := 0; i < n; i++ {
				if sp.Avoids(rng, vb, c, 500) {
					ok++
				}
			}
			mc := float64(ok) / float64(n)
			if got := sp.AvoidProbability(vb, c, 500); math.Abs(got-mc) > 0.01 {
				t.Errorf("%v kn %v : intégrale %.3f vs Monte-Carlo %.3f", kn, c, got, mc)
			}
		}
	}
	if sp.AvoidProbability(5, ClassXL, 20) != 0 {
		t.Error("fond trop peu profond : l'évitement doit être impossible")
	}
}

func TestLethalityTable(t *testing.T) {
	// Valeurs publiées par Garrison et al. 2025 (tableau 4, hors baleine à bosse,
	// 10 nœuds). On tolère 0,003 car les coefficients sont arrondis.
	cases := []struct {
		c    SizeClass
		v    float64
		want float64
	}{
		{ClassS, 10, 0.389}, {ClassM, 10, 0.416}, {ClassL, 10, 0.541}, {ClassXL, 10, 0.886},
	}
	for _, k := range cases {
		got := PLethal(k.v, k.c, false)
		if math.Abs(got-k.want) > 0.003 {
			t.Errorf("PLethal(%v kn, %v) = %.3f, attendu ≈ %.3f", k.v, k.c, got, k.want)
		}
	}
	// La létalité doit augmenter avec la vitesse et avec la taille du navire.
	for _, c := range []SizeClass{ClassS, ClassM, ClassL, ClassXL} {
		if PLethal(8, c, false) >= PLethal(16, c, false) {
			t.Errorf("classe %v : la létalité doit croître avec la vitesse", c)
		}
	}
	if !(PLethal(12, ClassS, false) < PLethal(12, ClassM, false) && PLethal(12, ClassM, false) < PLethal(12, ClassL, false) &&
		PLethal(12, ClassL, false) < PLethal(12, ClassXL, false)) {
		t.Error("à vitesse égale, la létalité doit croître de S à XL")
	}
}

// Affiche des ordres de grandeur pour calibrer la simulation (go test -v).
func TestPrintSummary(t *testing.T) {
	sp := RightWhaleDefaults()
	rng := rand.New(rand.NewSource(1))
	r := CriticalRadius(sp.LengthMean, sp.LengthMean*sp.WidthOverLength)
	S := 1e8 // cellule de 10 x 10 km
	t.Logf("rayon critique r = %.2f m", r)
	t.Logf("%6s | %14s | %10s %10s | %8s %8s", "nœuds", "renc./10 km", "Pévit L", "Pévit XL", "Pmort L", "Pmort XL")
	for _, kn := range []float64{8, 10, 12, 15, 20, 25, 30} {
		vb := kn / MsToKnots
		dist := 10000.0
		enc := EncounterRate(vb, 0.389, r, S) * dist / vb
		av := func(c SizeClass) float64 {
			n, ok := 100000, 0
			for i := 0; i < n; i++ {
				if sp.Avoids(rng, vb, c, 200) {
					ok++
				}
			}
			return float64(ok) / float64(n)
		}
		t.Logf("%6.0f | %14.2e | %10.2f %10.2f | %8.2f %8.2f", kn, enc, av(ClassL), av(ClassXL),
			PLethal(kn, ClassL, false), PLethal(kn, ClassXL, false))
	}
}

// Même vitesse (bateau qui suit un cétacé) : alpha peut valoir un peu plus que 1 à cause des arrondis, il ne faut pas de NaN.
func TestEncounterRateEqualSpeeds(t *testing.T) {
	v := 1.870191777937855
	for _, vb := range []float64{v, 1.8701917779149104, math.Nextafter(v, 2)} {
		if l := EncounterRate(vb, v, 2, 1e6); math.IsNaN(l) || l <= 0 {
			t.Fatalf("EncounterRate(%v, %v) = %v", vb, v, l)
		}
	}
}

// Létalité encadrée pour les petits odontocètes (hors GLM) : en hypothèse
// haute, toute collision avec un navire L ou XL est mortelle, S et M gardent
// le GLM. Pour le cachalot et le Bryde rien ne change.
func TestLethalityBounds(t *testing.T) {
	sp := CanarySpecies()
	for _, name := range []string{"globicephale", "ziphius"} {
		s := sp[name]
		if !s.LethalityOutOfDomain {
			t.Fatalf("%s devrait être hors domaine du GLM", name)
		}
		for _, c := range []SizeClass{ClassS, ClassM, ClassL, ClassXL} {
			low, high := s.PLethalFor(5, c, LethalityLow), s.PLethalFor(5, c, LethalityHigh)
			if low != PLethal(5, c, false) {
				t.Errorf("%s %v : hypothèse basse %.3f ≠ GLM", name, c, low)
			}
			want := low
			if c >= ClassL {
				want = 1
			}
			if high != want {
				t.Errorf("%s %v : hypothèse haute %.3f, attendu %.3f", name, c, high, want)
			}
		}
	}
	for _, name := range []string{"cachalot", "rorqual_bryde"} {
		s := sp[name]
		if s.LethalityOutOfDomain || s.PLethalFor(12, ClassXL, LethalityHigh) != PLethal(12, ClassXL, false) {
			t.Errorf("%s : les deux hypothèses doivent donner le GLM", name)
		}
	}
}
