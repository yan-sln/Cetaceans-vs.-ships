package env

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// LoadESRIASCII charge une grille de profondeur au format ESRI ASCII (voir
// data/bathymetrie/README.md, ou un export QGIS). Coordonnées en mètres
// (UTM 28N), profondeurs positives en mètres, et NODATA pour la terre
// (on stocke -1). La première ligne de données est la plus au nord.
func LoadESRIASCII(path string) (*Grid, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(bufio.NewReaderSize(f, 1<<20))
	sc.Split(bufio.ScanWords)

	// En-tête : des paires "clé valeur" jusqu'à tomber sur un nombre.
	head := map[string]float64{}
	center := false
	var first string // premier mot de données, lu en trop par la boucle de l'en-tête
	for sc.Scan() {
		word := sc.Text()
		if _, err := strconv.ParseFloat(word, 64); err == nil {
			first = word
			break
		}
		key := strings.ToLower(word)
		if key == "xllcenter" || key == "yllcenter" {
			center = true
			key = strings.Replace(key, "center", "corner", 1)
		}
		if !sc.Scan() {
			return nil, fmt.Errorf("%s : en-tête incomplet après %q", path, word)
		}
		v, err := strconv.ParseFloat(sc.Text(), 64)
		if err != nil {
			return nil, fmt.Errorf("%s : valeur de %q invalide : %v", path, word, err)
		}
		head[key] = v
	}
	for _, k := range []string{"ncols", "nrows", "xllcorner", "yllcorner", "cellsize"} {
		if _, ok := head[k]; !ok {
			return nil, fmt.Errorf("%s : clé %q absente de l'en-tête", path, k)
		}
	}
	nodata, hasNodata := head["nodata_value"]
	nx, ny, cs := int(head["ncols"]), int(head["nrows"]), head["cellsize"]
	origin := Vec2{head["xllcorner"], head["yllcorner"]}
	if center {
		origin = origin.Sub(Vec2{cs / 2, cs / 2})
	}

	g := NewGrid(origin, cs, nx, ny, 0)
	for r := 0; r < ny; r++ {
		j := ny - 1 - r // la ligne 0 du fichier est au nord
		for i := 0; i < nx; i++ {
			word := first
			if word != "" {
				first = ""
			} else if sc.Scan() {
				word = sc.Text()
			} else {
				return nil, fmt.Errorf("%s : données incomplètes (ligne %d, colonne %d)", path, r, i)
			}
			v, err := strconv.ParseFloat(word, 64)
			if err != nil {
				return nil, fmt.Errorf("%s : %v", path, err)
			}
			if hasNodata && v == nodata {
				v = -1 // terre
			}
			g.SetDepth(Cell{i, j}, v)
		}
	}
	return g, sc.Err()
}

// NearestNavigable renvoie le centre de la cellule navigable (plus de minDepth
// de fond) la plus proche de p. On cherche en anneaux de plus en plus grands,
// jusqu'à maxCells. Sert à recaler un port qui tombe sur la terre à cause de
// la résolution du trait de côte.
func (g *Grid) NearestNavigable(p Vec2, minDepth float64, maxCells int) (Vec2, bool) {
	c0, ok := g.CellOf(p)
	if ok && g.Depth(c0) > minDepth {
		return p, true
	}
	for r := 1; r <= maxCells; r++ {
		best, bestD, found := Vec2{}, math.Inf(1), false
		for di := -r; di <= r; di++ {
			for dj := -r; dj <= r; dj++ {
				if max(abs(di), abs(dj)) != r {
					continue // on ne regarde que l'anneau de rayon r
				}
				c := Cell{c0.I + di, c0.J + dj}
				if g.Valid(c) && g.Depth(c) > minDepth {
					if d := g.Center(c).Dist(p); d < bestD {
						best, bestD, found = g.Center(c), d, true
					}
				}
			}
		}
		if found {
			return best, true
		}
	}
	return p, false
}

// SegmentNavigable vérifie qu'un trajet en ligne droite ne passe que par des
// cellules navigables (on teste tous les quarts de cellule).
func (g *Grid) SegmentNavigable(a, b Vec2, minDepth float64) bool {
	n := int(math.Ceil(a.Dist(b)/(g.CellSize/4))) + 1
	for k := 0; k <= n; k++ {
		c, ok := g.CellOf(a.Lerp(b, float64(k)/float64(n)))
		if !ok || g.Depth(c) <= minDepth {
			return false
		}
	}
	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
