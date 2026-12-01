package env

import "math"

// Grid découpe la zone d'étude en cellules carrées. Chaque cellule a une
// profondeur (m, positive, 0 ou moins = terre) et une densité de cétacés par
// espèce, qui sert à placer les animaux et à orienter leurs déplacements.
type Grid struct {
	Origin   Vec2    // coin bas-gauche
	CellSize float64 // m
	NX, NY   int

	depth   []float64
	density map[string][]float64
}

// Cell identifie une cellule par ses indices.
type Cell struct{ I, J int }

// NewGrid crée une grille uniforme (profondeur constante, densité nulle).
func NewGrid(origin Vec2, cellSize float64, nx, ny int, depth float64) *Grid {
	g := &Grid{Origin: origin, CellSize: cellSize, NX: nx, NY: ny,
		depth: make([]float64, nx*ny), density: map[string][]float64{}}
	for k := range g.depth {
		g.depth[k] = depth
	}
	return g
}

func (g *Grid) idx(c Cell) int    { return c.J*g.NX + c.I }
func (g *Grid) CellArea() float64 { return g.CellSize * g.CellSize }
func (g *Grid) Valid(c Cell) bool { return c.I >= 0 && c.J >= 0 && c.I < g.NX && c.J < g.NY }
func (g *Grid) Center(c Cell) Vec2 {
	return g.Origin.Add(Vec2{(float64(c.I) + 0.5) * g.CellSize, (float64(c.J) + 0.5) * g.CellSize})
}

// CellOf renvoie la cellule contenant p (ok = false hors de la grille).
func (g *Grid) CellOf(p Vec2) (Cell, bool) {
	q := p.Sub(g.Origin)
	c := Cell{int(math.Floor(q.X / g.CellSize)), int(math.Floor(q.Y / g.CellSize))}
	return c, g.Valid(c)
}

func (g *Grid) SetDepth(c Cell, d float64) { g.depth[g.idx(c)] = d }
func (g *Grid) Depth(c Cell) float64       { return g.depth[g.idx(c)] }

func (g *Grid) SetDensity(species string, c Cell, v float64) {
	if g.density[species] == nil {
		g.density[species] = make([]float64, g.NX*g.NY)
	}
	g.density[species][g.idx(c)] = v
}

func (g *Grid) Density(species string, c Cell) float64 {
	d := g.density[species]
	if d == nil || !g.Valid(c) {
		return 0
	}
	return d[g.idx(c)]
}

// DensityGradient renvoie le gradient de densité au point p (différences
// centrées), c'est-à-dire la direction où la densité augmente.
func (g *Grid) DensityGradient(species string, p Vec2) Vec2 {
	c, ok := g.CellOf(p)
	if !ok {
		return Vec2{}
	}
	at := func(di, dj int) float64 {
		n := Cell{c.I + di, c.J + dj}
		if !g.Valid(n) {
			return g.Density(species, c)
		}
		return g.Density(species, n)
	}
	return Vec2{(at(1, 0) - at(-1, 0)) / (2 * g.CellSize), (at(0, 1) - at(0, -1)) / (2 * g.CellSize)}
}
