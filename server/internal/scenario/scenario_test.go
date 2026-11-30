package scenario

import (
	"os"
	"testing"

	"server/internal/env"
)

// Scénario complet construit à partir des données du dépôt (data/).
func TestBuildCanaryScenario(t *testing.T) {
	p := DefaultParams()
	for _, f := range []*string{&p.Bathy, &p.Routes, &p.Zones} {
		*f = "../../" + *f
		if _, err := os.Stat(*f); err != nil {
			t.Skip("données absentes :", *f)
		}
	}
	sc, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	boats, whales := sc.Env.Boats(), sc.Env.Whales()
	if len(boats) < 100 || len(whales) < 1000 {
		t.Fatalf("%d navires et %d cétacés : scénario incomplet", len(boats), len(whales))
	}
	if len(sc.Agents) != len(boats)+len(whales) {
		t.Fatalf("%d agents pour %d corps", len(sc.Agents), len(boats)+len(whales))
	}
	types := map[string]int{}
	for _, b := range boats {
		types[b.Type]++
	}
	for _, vt := range []string{env.TypePassager, env.TypeCargo, env.TypePetrolier, env.TypePeche, env.TypeAutre, env.TypePetit, env.TypeObservation} {
		if types[vt] == 0 {
			t.Errorf("aucun navire de type %s", vt)
		}
	}
	if len(sc.Routes) == 0 {
		t.Fatal("aucune route")
	}
}
