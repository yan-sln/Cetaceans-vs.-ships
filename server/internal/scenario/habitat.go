package scenario

// Habitat et effectifs des cétacés aux Canaries.
//
// Pour chaque espèce, la densité d'une cellule est le produit de quatre
// facteurs : profondeur, île la plus proche, distance à la côte et zone.
// On s'en sert pour placer les animaux et pour orienter leurs déplacements
// (voir agents.Whale). Le nombre total d'animaux est calé sur une estimation
// publiée pour une zone de référence :
//	N_total = N_ref * somme(densité sur la grille) / somme(densité sur la zone de référence)
// Sources [S#] et hypothèses [H] : docs/sources/SOURCES.md.

import (
	"math"
	"math/rand"
	"sort"

	"server/internal/env"
)

// Îles (centre approximatif). Chaque bout de terre prend le nom du centre le
// plus proche, puis chaque cellule de mer prend celui de la terre la plus proche.
var iles = []struct {
	nom      string
	lon, lat float64
}{
	{"El Hierro", -18.02, 27.74}, {"La Palma", -17.86, 28.68}, {"La Gomera", -17.23, 28.10},
	{"Tenerife", -16.60, 28.27}, {"Gran Canaria", -15.60, 27.95}, {"Fuerteventura", -14.05, 28.40},
	{"Lanzarote", -13.65, 29.05}, {"Afrique", -13.05, 27.45},
}

// geo : couches calculées une seule fois sur la grille.
type geo struct {
	g      *env.Grid
	cote   []float64 // distance à la terre (m)
	ile    []string  // île la plus proche
	iso500 []float64 // distance aux eaux de moins de 500 m (terre comprise)
	soTF   []bool    // sud-ouest de Tenerife (ZEC Teno-Rasca et abords)
}

func newGeo(g *env.Grid) *geo {
	n := g.NX * g.NY
	terre := func(c env.Cell) bool { return g.Depth(c) <= 0 }
	label, nc := g.Components(terre)
	// nom de chaque bout de terre : le centre d'île le plus proche
	sx, sy, cnt := make([]float64, nc), make([]float64, nc), make([]float64, nc)
	for k, l := range label {
		if l >= 0 {
			p := g.Center(g.CellAt(k))
			sx[l], sy[l], cnt[l] = sx[l]+p.X, sy[l]+p.Y, cnt[l]+1
		}
	}
	nomComp := make([]string, nc)
	for l := range nomComp {
		c := env.Vec2{X: sx[l] / cnt[l], Y: sy[l] / cnt[l]}
		best := math.Inf(1)
		for _, il := range iles {
			if d := env.LonLat(il.lon, il.lat).Dist(c); d < best {
				best, nomComp[l] = d, il.nom
			}
		}
	}
	G := &geo{g: g, ile: make([]string, n), soTF: make([]bool, n)}
	var from []int
	G.cote, from = g.DistanceFrom(terre)
	G.iso500, _ = g.DistanceFrom(func(c env.Cell) bool { return g.Depth(c) < 500 })
	min, max := env.LonLat(-17.15, 27.80), env.LonLat(-16.45, 28.45)
	for k := range G.ile {
		if from[k] >= 0 {
			G.ile[k] = nomComp[label[from[k]]]
		}
		p := g.Center(g.CellAt(k))
		G.soTF[k] = G.ile[k] == "Tenerife" && p.X >= min.X && p.X <= max.X && p.Y >= min.Y && p.Y <= max.Y
	}
	return G
}

// modele : préférences d'habitat et calage de l'effectif d'une espèce.
type modele struct {
	profondeur [][2]float64                // (profondeur m, densité relative), interpolation linéaire entre les points
	ile        map[string]float64          // poids par île la plus proche
	ileDefaut  float64                     // poids des îles absentes de la table
	cote       func(d float64) float64     // facteur selon la distance à la côte (m), nil = 1
	zone       func(G *geo, k int) float64 // facteur en plus, nil = 1
	ref        func(G *geo, k int) bool    // zone où l'estimation publiée a été faite
	nRef       float64                     // individus dans la zone de référence
	saison     func(mois int) float64      // facteur selon la saison, nil = 1
	refTexte   string                      // pour l'affichage
}

func interp(t [][2]float64, x float64) float64 {
	if x <= t[0][0] {
		return t[0][1]
	}
	for i := 1; i < len(t); i++ {
		if x <= t[i][0] {
			f := (x - t[i-1][0]) / (t[i][0] - t[i-1][0])
			return t[i-1][1] + f*(t[i][1]-t[i-1][1])
		}
	}
	return t[len(t)-1][1]
}

// decroit : vaut 1 jusqu'à d0, puis baisse en ligne droite jusqu'au plancher à d1.
func decroit(d0, d1, plancher float64) func(float64) float64 {
	return func(d float64) float64 {
		switch {
		case d <= d0:
			return 1
		case d >= d1:
			return plancher
		}
		return 1 - (1-plancher)*(d-d0)/(d1-d0)
	}
}

var modeles = map[string]modele{
	// Cachalot : 224 individus (IC 95 % : 120-418) entre l'isobathe 500 m et
	// 27 km plus loin, avec plus de détections quand c'est plus profond [S26].
	// En dehors, on met moins d'animaux [H].
	"cachalot": {
		profondeur: [][2]float64{{0, 0}, {200, 0}, {500, 0.25}, {1000, 0.7}, {1500, 1}, {2000, 1}}, // [S26][H]
		ileDefaut:  1, ile: map[string]float64{"Afrique": 0},
		zone: func(G *geo, k int) float64 {
			if refCachalot(G, k) {
				return 1
			}
			return 0.3 // [H]
		},
		ref: refCachalot, nRef: 224,
		refTexte: "224 dans 52 933 km² (isobathe 500 m + 27 km) [S26]",
	},
	// Globicéphale tropical : vu surtout entre 900 et 1200 m de fond (1077 m en
	// moyenne) et à 5,8 km de la côte en moyenne. On en rencontre 3,4 fois moins
	// à La Gomera qu'à Tenerife, et aucun à El Hierro [S35]. La communauté du
	// sud-ouest de Tenerife compte 636 individus (362 résidents en 2015-2020,
	// 1247 avec ceux de passage) [S36].
	"globicephale": {
		profondeur: [][2]float64{{0, 0}, {100, 0}, {500, 0.3}, {900, 1}, {1200, 1}, {1600, 0.5}, {2000, 0.25}}, // [S35]
		// La Gomera : 0,64 observation / 100 km contre 2,16 à Tenerife [S35]. Les
		// autres îles : peu d'observations, effort inconnu [S35][H]. Reste de Tenerife [H].
		ile: map[string]float64{"Tenerife": 0.15, "La Gomera": 0.3, "Gran Canaria": 0.05, "Fuerteventura": 0.05,
			"Lanzarote": 0.05, "La Palma": 0.02, "El Hierro": 0.005, "Afrique": 0},
		cote: decroit(10000, 40000, 0.01), // 5,8 km de la côte en moyenne [S35][H]
		zone: func(G *geo, k int) float64 {
			if G.soTF[k] {
				return 1 / 0.15 // le SO de Tenerife a le poids 1 (0,15 pour le reste de Tenerife)
			}
			return 1
		},
		ref:      func(G *geo, k int) bool { return G.soTF[k] },
		nRef:     636,
		refTexte: "636 au SO de Tenerife (362–1247) [S36]",
	},
	// Baleine à bec de Cuvier : densité max vers l'isobathe 1000 m, 90 % des
	// groupes entre 325 et 1660 m [S38]. El Hierro : 47 individus en 2018-2019
	// (39 en 2012-2015) [S37][S36]. Ailleurs on garde le même habitat mais avec
	// 4 fois moins d'animaux [H], car El Hierro est le seul endroit où on a décrit
	// une population résidente.
	"ziphius": {
		profondeur: [][2]float64{{0, 0}, {200, 0}, {325, 0.3}, {1000, 1}, {1660, 0.3}, {2000, 0.15}}, // [S38]
		ileDefaut:  0.25, ile: map[string]float64{"El Hierro": 1, "Afrique": 0},                      // [H]
		cote:     decroit(20000, 40000, 0.1), // populations liées aux îles [S36][H]
		ref:      func(G *geo, k int) bool { return G.ile[k] == "El Hierro" && G.cote[k] <= 20000 },
		nRef:     47,
		refTexte: "47 autour d'El Hierro (2018–2019) [S37]",
	},
	// Rorqual de Bryde : il vient surtout au printemps et en été [S40][S41], et
	// préfère les eaux côtières [S40][S42]. Le meilleur habitat est entre Tenerife
	// et La Gomera, puis au sud de Gran Canaria [S41][S40]. Il y a 51 individus
	// dans le catalogue de photo-id des Canaries [S39], on en met environ 30 en
	// même temps en haute saison [H].
	"rorqual_bryde": {
		profondeur: [][2]float64{{0, 0}, {20, 0.3}, {100, 1}, {2000, 1}}, // [H]
		ileDefaut:  0.3, ile: map[string]float64{"Tenerife": 1, "La Gomera": 1, "Gran Canaria": 0.7, "Afrique": 0.1},
		cote:     func(d float64) float64 { return math.Exp(-d / 20000) }, // [S40][S42][H]
		ref:      func(G *geo, k int) bool { return true },
		nRef:     30,
		saison:   func(m int) float64 { return map[bool]float64{true: 1, false: 0.3}[m >= 3 && m <= 9] }, // [S41][H]
		refTexte: "30 dans l'archipel en haute saison (catalogue : 51) [S39][H]",
	},
}

// lisser : flou par moyenne glissante (rayon r cellules). Avec plusieurs passes ça ressemble à un flou gaussien.
func lisser(a []float64, nx, ny, r, n int) []float64 {
	cur := append([]float64(nil), a...)
	tmp := make([]float64, len(a))
	for pass := 0; pass < n; pass++ {
		for j := 0; j < ny; j++ { // horizontal
			for i := 0; i < nx; i++ {
				s, c := 0.0, 0
				for di := -r; di <= r; di++ {
					if ii := i + di; ii >= 0 && ii < nx {
						s, c = s+cur[j*nx+ii], c+1
					}
				}
				tmp[j*nx+i] = s / float64(c)
			}
		}
		for j := 0; j < ny; j++ { // vertical
			for i := 0; i < nx; i++ {
				s, c := 0.0, 0
				for dj := -r; dj <= r; dj++ {
					if jj := j + dj; jj >= 0 && jj < ny {
						s, c = s+tmp[jj*nx+i], c+1
					}
				}
				cur[j*nx+i] = s / float64(c)
			}
		}
	}
	return cur
}

func refCachalot(G *geo, k int) bool {
	return G.g.Depth(G.g.CellAt(k)) >= 500 && G.iso500[k] <= 27000
}

// population : densité brute d'une espèce (pour placer et compter).
type population struct {
	espece string
	brute  []float64
	n      int
	ref    string
}

// habitatEtEffectifs remplit la densité de la grille pour chaque espèce et
// renvoie les effectifs. mois va de 1 à 12, mult multiplie tout.
func habitatEtEffectifs(g *env.Grid, mois int, mult float64) []population {
	G := newGeo(g)
	var pops []population
	especes := make([]string, 0, len(modeles))
	for sp := range modeles {
		especes = append(especes, sp)
	}
	sort.Strings(especes)
	for _, sp := range especes {
		m := modeles[sp]
		// Poids régional (île x zone), lissé sur environ 15 km pour ne pas avoir de
		// frontière nette entre deux îles voisines.
		poids := make([]float64, g.NX*g.NY)
		for k := range poids {
			w, ok := m.ile[G.ile[k]]
			if !ok {
				w = m.ileDefaut
			}
			if m.zone != nil {
				w *= m.zone(G, k)
			}
			poids[k] = w
		}
		poids = lisser(poids, g.NX, g.NY, 8, 2)
		brute := make([]float64, g.NX*g.NY)
		tot, totRef, maxi := 0.0, 0.0, 0.0
		for k := range brute {
			c := g.CellAt(k)
			d := g.Depth(c)
			if d <= 3 { // terre ou pas assez profond
				continue
			}
			v := interp(m.profondeur, d) * poids[k]
			if m.cote != nil {
				v *= m.cote(G.cote[k])
			}
			brute[k] = v
			tot += v
			if m.ref(G, k) {
				totRef += v
			}
			maxi = math.Max(maxi, v)
		}
		// Pour les déplacements : un petit minimum en mer pour qu'aucune zone ne soit bloquante.
		for k, v := range brute {
			c := g.CellAt(k)
			if g.Depth(c) <= 3 {
				g.SetDensity(sp, c, 0)
			} else {
				g.SetDensity(sp, c, math.Max(v, 1e-3*maxi))
			}
		}
		n := m.nRef * tot / totRef * mult
		if m.saison != nil {
			n *= m.saison(mois)
		}
		pops = append(pops, population{espece: sp, brute: brute, n: int(math.Round(n)), ref: m.refTexte})
	}
	return pops
}

// placer tire une position au hasard, proportionnellement à la densité brute.
func (p population) placer(g *env.Grid, rng *rand.Rand, cum []float64) env.Vec2 {
	u := rng.Float64() * cum[len(cum)-1]
	k := sort.SearchFloat64s(cum, u)
	o := g.Center(g.CellAt(k)).Sub(env.Vec2{X: g.CellSize / 2, Y: g.CellSize / 2})
	return o.Add(env.Vec2{X: rng.Float64() * g.CellSize, Y: rng.Float64() * g.CellSize})
}

func (p population) cumul() []float64 {
	cum := make([]float64, len(p.brute))
	s := 0.0
	for k, v := range p.brute {
		s += v
		cum[k] = s
	}
	return cum
}

// densite renvoie la densité attendue de chaque cellule (individus/km²), pour QGIS.
func (p population) densite(g *env.Grid) []float64 {
	tot := 0.0
	for _, v := range p.brute {
		tot += v
	}
	km2 := g.CellArea() / 1e6
	out := make([]float64, len(p.brute))
	for k, v := range p.brute {
		out[k] = float64(p.n) * v / tot / km2
	}
	return out
}
