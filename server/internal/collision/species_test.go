package collision

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

func TestCanarySpeciesConsistency(t *testing.T) {
	for name, sp := range CanarySpecies() {
		if sp.DescentMin <= 0 || sp.DescentMax <= sp.DescentMin {
			t.Errorf("%s : plage de descente invalide", name)
		}
		sum := 0.0
		for st, f := range sp.StateBudget {
			sum += f
			p5, ok5 := sp.PropAbove5[st]
			p15, ok15 := sp.PropAbove15[st]
			if !ok5 || !ok15 {
				t.Errorf("%s : état %q sans P_surface", name, st)
			}
			if p5 > p15+1e-9 {
				t.Errorf("%s/%s : P(<5 m)=%.2f > P(<15 m)=%.2f", name, st, p5, p15)
			}
		}
		if math.Abs(sum-1) > 1e-9 {
			t.Errorf("%s : budget-temps = %.3f ≠ 1", name, sum)
		}
	}
}

// go test -v -run Summary : ordres de grandeur par espèce.
func TestSpeciesSummary(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	sps := CanarySpecies()
	names := make([]string, 0, len(sps))
	for n := range sps {
		names = append(names, n)
	}
	sort.Strings(names)
	t.Logf("%-14s %6s %6s %7s | %8s %8s | %10s %10s | %10s %10s",
		"espèce", "L(m)", "r(m)", "v(m/s)", "P5 moy", "P15 moy", "Pévit L15", "Pévit XL25", "Pcoll L15", "Pcoll XL25")
	for _, n := range names {
		sp := sps[n]
		r := CriticalRadius(sp.LengthMean, sp.LengthMean*sp.WidthOverLength)
		vmean := sp.SpeedScale * math.Gamma(1+1/sp.SpeedShape)
		p5, p15 := 0.0, 0.0
		for st, f := range sp.StateBudget {
			p5 += f * sp.PropAbove5[st]
			p15 += f * sp.PropAbove15[st]
		}
		// P(collision | rencontre) = somme sur les états de budget * P_surface * (1 - P_évit), fond à 1000 m
		pcoll := func(kn float64, c SizeClass) (avoid, coll float64) {
			const n = 50000
			vb := kn / MsToKnots
			ok := 0
			for i := 0; i < n; i++ {
				if sp.Avoids(rng, vb, c, 1000) {
					ok++
				}
			}
			avoid = float64(ok) / n
			for st, f := range sp.StateBudget {
				ps := sp.PropAtStrikeDepth(st, c)
				pa := avoid
				if sp.Unresponsive[st] {
					pa = 0
				}
				coll += f * ps * (1 - pa)
			}
			return
		}
		aL, cL := pcoll(15, ClassL)
		aX, cX := pcoll(25, ClassXL)
		t.Logf("%-14s %6.1f %6.2f %7.2f | %8.2f %8.2f | %10.3f %10.3f | %10.3f %10.3f",
			n, sp.LengthMean, r, vmean, p5, p15, aL, aX, cL, cX)
	}
}
