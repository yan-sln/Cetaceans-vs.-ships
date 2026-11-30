package env

// Bruit des navires et niveau reçu par les cétacés.
//
// Niveau source d'un navire (dB re 1 µPa à 1 m, entre 20 Hz et 40 kHz) :
//
//	SL = SL_type + écart_navire + 15,39 * log10(v / v_ref)
//
// SL_type, v_ref et l'écart-type viennent des 1 582 passages mesurés par
// Veirs et al. 2016 [S43], et d'Arranz et al. 2021 à Tenerife pour les
// bateaux d'observation [S44]. Les 15,39 dB par décade de vitesse viennent
// de Chion et al. 2019 [S45].
//
// Propagation : on perd 18,6 * log10(r) dB (mesuré par Veirs et al. [S43]).
// On ne compte pas l'absorption, le bruit est surtout en basses fréquences.
//
// Devant le navire on entend beaucoup moins (la coque cache l'hélice) [S46].
// On met -12 dB dans un cône de 30° de chaque côté du cap [H].
//
// Le niveau reçu est la somme des intensités de tous les navires, plus le
// bruit ambiant (95 dB, mer calme en eau profonde [H]).

import (
	"hash/fnv"
	"math"
	"math/rand"

	"server/internal/collision"
)

// NoiseProfile : niveau source moyen d'un type de navire à sa vitesse de référence.
type NoiseProfile struct {
	SL    float64 // dB re 1 µPa à 1 m
	RefKn float64 // vitesse à laquelle SL a été mesuré (moyenne du type)
	SD    float64 // écart-type entre navires du même type
}

// NoiseProfiles par type de navire [S43][S44].
var NoiseProfiles = map[string]NoiseProfile{
	TypeCargo:       {SL: 175, RefKn: 14.4, SD: 5}, // cargo : 175 +/- 5 dB à 7,4 m/s [S43]
	TypePetrolier:   {SL: 174, RefKn: 13.8, SD: 4}, // tanker : 174 +/- 4 dB à 7,1 m/s [S43]
	TypePassager:    {SL: 166, RefKn: 14.4, SD: 8}, // passenger : 166 +/- 8 dB à 7,4 m/s [S43]
	TypePeche:       {SL: 164, RefKn: 9.1, SD: 9},  // fishing : 164 +/- 9 dB à 4,7 m/s [S43]
	TypeAutre:       {SL: 163, RefKn: 11.3, SD: 9}, // miscellaneous : 163 +/- 9 dB à 5,8 m/s [S43]
	TypePetit:       {SL: 159, RefKn: 12.4, SD: 9}, // pleasure craft : 159 +/- 9 dB à 6,4 m/s [S43]
	TypeObservation: {SL: 150, RefKn: 6, SD: 6},    // observation à 4-8 nœuds, de 140 dB (électrique) à 160 dB (catamaran) [S44]
	"navette":       {SL: 170, RefKn: 15, SD: 5},   // type utilisé dans les tests [H]
}

const (
	SpeedSlopeDB   = 15.39 // dB par décade de vitesse [S45]
	SpreadingDB    = 18.6  // dB par décade de distance [S43]
	BowNullDB      = 12    // atténuation devant le navire [S46][H]
	BowNullHalfDeg = 30    // demi-angle du cône devant le navire [H]
	AmbientDB      = 95.0  // bruit ambiant large bande [H]
	NoiseCutoffDB  = 100   // en dessous on ne compte pas le navire (pour aller plus vite)
	noiseBucket    = 20000 // m, taille des cases de l'index spatial
)

// SourceLevel renvoie le niveau source d'un navire de ce type avec son écart
// propre, à la vitesse v (m/s). Un navire arrêté ne fait pas de bruit (-Inf).
func SourceLevel(vesselType string, offset, v float64) float64 {
	p, ok := NoiseProfiles[vesselType]
	if !ok {
		p = NoiseProfiles["navette"]
	}
	kn := v * collision.MsToKnots
	if kn <= 0.1 {
		return math.Inf(-1)
	}
	return p.SL + offset + SpeedSlopeDB*math.Log10(kn/p.RefKn)
}

// TransmissionLoss renvoie la perte de propagation (dB) à r mètres.
func TransmissionLoss(r float64) float64 { return SpreadingDB * math.Log10(math.Max(r, 10)) }

// soundOffset : écart propre au navire, tiré une seule fois à partir de son
// identifiant (donc toujours le même), limité à +/- 2 écarts-types.
func soundOffset(id, vesselType string) float64 {
	p, ok := NoiseProfiles[vesselType]
	if !ok {
		return 0
	}
	h := fnv.New64a()
	h.Write([]byte("bruit:" + id))
	z := rand.New(rand.NewSource(int64(h.Sum64()))).NormFloat64()
	return p.SD * math.Max(-2, math.Min(2, z))
}

type noiseSource struct {
	pos     Vec2
	heading float64
	sl      float64
	rmax2   float64
}

var cosBowNull = math.Cos(BowNullHalfDeg * math.Pi / 180)

// intensityAt renvoie l'intensité reçue de la source au point p (10^(dB/10)),
// le vecteur source -> p et sa longueur. ok = false au-delà de la portée.
func (s noiseSource) intensityAt(p Vec2) (i float64, d Vec2, r float64, ok bool) {
	d = p.Sub(s.pos)
	r2 := d.X*d.X + d.Y*d.Y
	if r2 > s.rmax2 {
		return 0, d, 0, false
	}
	r = math.Sqrt(r2)
	lvl := s.sl - TransmissionLoss(r)
	if r > 0 && (d.X*math.Cos(s.heading)+d.Y*math.Sin(s.heading))/r > cosBowNull {
		lvl -= BowNullDB // devant le navire on l'entend moins
	}
	return math.Pow(10, lvl/10), d, r, true
}

// rebuildNoiseLocked recalcule les sources (à la fin de Resolve, verrou pris).
func (e *Environment) rebuildNoiseLocked() {
	e.noise = e.noise[:0]
	e.noiseIdx = map[[2]int][]int{}
	for _, id := range sortedKeys(e.boats) {
		b := e.boats[id]
		b.SourceLevel = SourceLevel(b.Type, b.SoundOffset, b.Speed)
		if math.IsInf(b.SourceLevel, -1) {
			continue
		}
		rmax := math.Min(30000, math.Pow(10, (b.SourceLevel-NoiseCutoffDB)/SpreadingDB))
		k := len(e.noise)
		e.noise = append(e.noise, noiseSource{b.Pos, b.Heading, b.SourceLevel, rmax * rmax})
		i0, j0 := int(math.Floor((b.Pos.X-rmax)/noiseBucket)), int(math.Floor((b.Pos.Y-rmax)/noiseBucket))
		i1, j1 := int(math.Floor((b.Pos.X+rmax)/noiseBucket)), int(math.Floor((b.Pos.Y+rmax)/noiseBucket))
		for i := i0; i <= i1; i++ {
			for j := j0; j <= j1; j++ {
				e.noiseIdx[[2]int{i, j}] = append(e.noiseIdx[[2]int{i, j}], k)
			}
		}
	}
}

// NoiseAt renvoie le niveau reçu au point p (dB re 1 µPa), et la direction
// moyenne pour s'éloigner des navires, pondérée par leur intensité
// (vecteur unitaire, nul si on n'entend aucun navire).
func (e *Environment) NoiseAt(p Vec2) (rl float64, away Vec2) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.noiseAtLocked(p)
}

func (e *Environment) noiseAtLocked(p Vec2) (float64, Vec2) {
	I := math.Pow(10, AmbientDB/10)
	var away Vec2
	key := [2]int{int(math.Floor(p.X / noiseBucket)), int(math.Floor(p.Y / noiseBucket))}
	for _, k := range e.noiseIdx[key] {
		i, d, r, ok := e.noise[k].intensityAt(p)
		if !ok {
			continue
		}
		I += i
		if r > 0 {
			away = away.Add(d.Scale(i / r))
		}
	}
	if n := away.Norm(); n > 0 {
		away = away.Scale(1 / n)
	}
	return 10 * math.Log10(I), away
}

// SetNoiseResponse active ou coupe la réaction des cétacés au bruit (avant Run).
func (e *Environment) SetNoiseResponse(on bool) { e.mu.Lock(); e.noiseResponse = on; e.mu.Unlock() }

// NoiseResponse dit si les cétacés réagissent au bruit.
func (e *Environment) NoiseResponse() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.noiseResponse
}

// ReportNoise : le cétacé donne le niveau qu'il perçoit et s'il fuit (dans Act).
func (e *Environment) ReportNoise(id string, rl float64, responding bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if w, ok := e.whales[id]; ok {
		w.RL, w.Responding = rl, responding
	}
}

// NoiseStats : exposition au bruit et réactions pour chaque espèce.
type NoiseStats struct {
	Exposed120 float64 // individus x secondes au-dessus de 120 dB re 1 µPa
	Exposed140 float64 // individus x secondes au-dessus de 140 dB
	Fleeing    float64 // individus x secondes en fuite
	Responses  int     // nombre de fuites déclenchées
}

// NoiseStatsBySpecies renvoie une copie des statistiques de bruit.
func (e *Environment) NoiseStatsBySpecies() map[string]NoiseStats {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return copyValues(e.noiseStats)
}

// accumulateNoiseLocked met à jour les stats de bruit (appelé dans Resolve).
func (e *Environment) accumulateNoiseLocked() {
	for _, id := range sortedKeys(e.whales) {
		w := e.whales[id]
		if !w.Alive {
			continue
		}
		st := e.noiseStats[w.Species]
		if w.RL >= 120 {
			st.Exposed120 += e.Dt
		}
		if w.RL >= 140 {
			st.Exposed140 += e.Dt
		}
		if w.Responding {
			st.Fleeing += e.Dt
			if !w.wasResponding {
				st.Responses++
			}
		}
		w.wasResponding = w.Responding
	}
}

// EnableNoiseMap fait cumuler une carte du bruit moyen tous les every pas.
func (e *Environment) EnableNoiseMap(every int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.noiseMapEvery, e.noiseMap, e.noiseMapN = every, make([]float64, e.grid.NX*e.grid.NY), 0
}

func (e *Environment) sampleNoiseMapLocked() {
	g := e.grid
	for _, s := range e.noise {
		rmax := math.Sqrt(s.rmax2)
		c0, _ := g.CellOf(s.pos.Sub(Vec2{X: rmax, Y: rmax}))
		c1, _ := g.CellOf(s.pos.Add(Vec2{X: rmax, Y: rmax}))
		for i := max(0, c0.I); i <= min(g.NX-1, c1.I); i++ {
			for j := max(0, c0.J); j <= min(g.NY-1, c1.J); j++ {
				c := Cell{i, j}
				if in, _, _, ok := s.intensityAt(g.Center(c)); ok {
					e.noiseMap[g.idx(c)] += in
				}
			}
		}
	}
	e.noiseMapN++
}

// NoiseMap renvoie le niveau moyen de chaque cellule (dB re 1 µPa, moyenne des
// intensités avec le bruit ambiant), ou nil si la carte n'est pas activée.
func (e *Environment) NoiseMap() []float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.noiseMap == nil || e.noiseMapN == 0 {
		return nil
	}
	out := make([]float64, len(e.noiseMap))
	amb := math.Pow(10, AmbientDB/10)
	for k, v := range e.noiseMap {
		out[k] = 10 * math.Log10(amb+v/float64(e.noiseMapN))
	}
	return out
}
