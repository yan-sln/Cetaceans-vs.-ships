package env

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLonLatToUTMMatchesPyproj(t *testing.T) {
	// Valeurs de référence calculées avec pyproj (EPSG:4326 vers EPSG:32628)
	refs := []struct {
		name     string
		lon, lat float64
		x, y     float64
	}{
		{"LosCristianos", -16.719, 28.0455, 331040.386, 3103434.577},
		{"ElHierroW", -18.16, 27.72, 188411.191, 3070185.380},
		{"LanzaroteE", -13.42, 29.0, 653902.306, 3209014.559},
		{"CM", -15.0, 28.5, 500000.000, 3152591.955},
	}
	for _, r := range refs {
		p := LonLat(r.lon, r.lat)
		if d := p.Dist(Vec2{r.x, r.y}); d > 1 {
			t.Errorf("%s : écart %.2f m (obtenu %.1f, %.1f)", r.name, d, p.X, p.Y)
		}
	}
}

func TestLoadESRIASCII(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "g.asc")
	// 3 colonnes x 2 lignes, la ligne nord d'abord, -9999 = terre
	data := "ncols 3\nnrows 2\nxllcorner 1000\nyllcorner 2000\ncellsize 500\nNODATA_value -9999\n" +
		"10 20 -9999\n40 50 60\n"
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := LoadESRIASCII(path)
	if err != nil {
		t.Fatal(err)
	}
	if g.NX != 3 || g.NY != 2 || g.CellSize != 500 || g.Origin != (Vec2{1000, 2000}) {
		t.Fatalf("en-tête mal lu : %+v", g)
	}
	cases := map[Cell]float64{{0, 0}: 40, {2, 0}: 60, {0, 1}: 10, {2, 1}: -1}
	for c, want := range cases {
		if got := g.Depth(c); got != want {
			t.Errorf("cellule %v : %v, attendu %v", c, got, want)
		}
	}
	// le coin nord-est est de la terre, donc le point navigable le plus proche est une cellule voisine
	p, ok := g.NearestNavigable(g.Center(Cell{2, 1}), 0, 2)
	if !ok || p == g.Center(Cell{2, 1}) {
		t.Errorf("recalage raté : %v %v", p, ok)
	}
	if g.SegmentNavigable(g.Center(Cell{0, 1}), g.Center(Cell{2, 1}), 0) {
		t.Error("un segment qui finit sur la terre ne doit pas être navigable")
	}
}

// Teste la vraie grille si elle est là (quand on lance depuis la racine du projet).
func TestRealCanaryGrid(t *testing.T) {
	path := "../../data/bathymetrie/profondeur_canaries_1000m.asc"
	if _, err := os.Stat(path); err != nil {
		t.Skip("grille réelle absente :", path)
	}
	g, err := LoadESRIASCII(path)
	if err != nil {
		t.Fatal(err)
	}
	// Teide (centre de Tenerife) = terre ; canal entre Tenerife et La Gomera = profond
	if c, _ := g.CellOf(LonLat(-16.64, 28.27)); g.Depth(c) > 0 {
		t.Errorf("le centre de Tenerife devrait être terre (profondeur %.0f)", g.Depth(c))
	}
	if c, _ := g.CellOf(LonLat(-16.95, 28.08)); g.Depth(c) < 1000 {
		t.Errorf("le canal Tenerife–La Gomera devrait dépasser 1000 m (%.0f)", g.Depth(c))
	}
}
