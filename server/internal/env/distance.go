package env

import (
	"container/heap"
	"math"
)

// DistanceFrom calcule pour chaque cellule la distance (m) jusqu'à la cellule
// source la plus proche, et l'indice de celle-ci (j*NX + i), ou -1 si on ne
// peut pas l'atteindre. On utilise la distance du chanfrein sur 8 voisins
// (1 et racine de 2), qui reste à moins de 8 % de la vraie distance. Sert pour
// la distance à la côte, à une isobathe ou à l'île la plus proche.
func (g *Grid) DistanceFrom(source func(Cell) bool) (dist []float64, from []int) {
	n := g.NX * g.NY
	dist, from = make([]float64, n), make([]int, n)
	pq := &cellHeap{}
	for k := range dist {
		dist[k], from[k] = math.Inf(1), -1
		if c := (Cell{k % g.NX, k / g.NX}); source(c) {
			dist[k], from[k] = 0, k
			heap.Push(pq, cellItem{k, 0})
		}
	}
	steps := [8][3]float64{{1, 0, 1}, {-1, 0, 1}, {0, 1, 1}, {0, -1, 1},
		{1, 1, math.Sqrt2}, {1, -1, math.Sqrt2}, {-1, 1, math.Sqrt2}, {-1, -1, math.Sqrt2}}
	for pq.Len() > 0 {
		it := heap.Pop(pq).(cellItem)
		if it.d > dist[it.k] {
			continue
		}
		i, j := it.k%g.NX, it.k/g.NX
		for _, s := range steps {
			c := Cell{i + int(s[0]), j + int(s[1])}
			if !g.Valid(c) {
				continue
			}
			k2, d2 := g.idx(c), it.d+s[2]*g.CellSize
			if d2 < dist[k2] {
				dist[k2], from[k2] = d2, from[it.k]
				heap.Push(pq, cellItem{k2, d2})
			}
		}
	}
	return dist, from
}

// Components numérote les groupes de cellules voisines (8 voisins) qui
// vérifient in. Renvoie le numéro de chaque cellule (-1 si hors du masque)
// et le nombre de groupes.
func (g *Grid) Components(in func(Cell) bool) (label []int, n int) {
	label = make([]int, g.NX*g.NY)
	for k := range label {
		label[k] = -1
	}
	for k := range label {
		if label[k] >= 0 || !in(Cell{k % g.NX, k / g.NX}) {
			continue
		}
		stack := []int{k}
		label[k] = n
		for len(stack) > 0 {
			q := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			i, j := q%g.NX, q/g.NX
			for di := -1; di <= 1; di++ {
				for dj := -1; dj <= 1; dj++ {
					c := Cell{i + di, j + dj}
					if g.Valid(c) && label[g.idx(c)] < 0 && in(c) {
						label[g.idx(c)] = n
						stack = append(stack, g.idx(c))
					}
				}
			}
		}
		n++
	}
	return label, n
}

// CellAt renvoie la cellule d'indice k (l'inverse de l'indexation interne).
func (g *Grid) CellAt(k int) Cell { return Cell{k % g.NX, k / g.NX} }

type cellItem struct {
	k int
	d float64
}
type cellHeap []cellItem

func (h cellHeap) Len() int           { return len(h) }
func (h cellHeap) Less(a, b int) bool { return h[a].d < h[b].d }
func (h cellHeap) Swap(a, b int)      { h[a], h[b] = h[b], h[a] }
func (h *cellHeap) Push(x any)        { *h = append(*h, x.(cellItem)) }
func (h *cellHeap) Pop() any {
	old := *h
	it := old[len(old)-1]
	*h = old[:len(old)-1]
	return it
}
