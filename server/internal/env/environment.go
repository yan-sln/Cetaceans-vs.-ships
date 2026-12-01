package env

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"sync"

	"server/internal/collision"
)

// BoatBody : l'état physique d'un navire. C'est l'environnement qui le garde,
// l'agent le lit dans Percept et le change avec UpdateBoat dans Act.
type BoatBody struct {
	ID       string
	Type     string  // type de navire (TypeCargo, TypePassager...), sert aussi pour les stats par type
	Length   float64 // m
	Class    collision.SizeClass
	Pos      Vec2
	Heading  float64 // rad
	Speed    float64 // m/s
	Distance float64 // m parcourus (pour le coût)
	SlowTime float64 // s passées sous la vitesse de croisière (pour le coût)

	SoundOffset float64 // dB, écart de ce navire par rapport à la moyenne de son type (tiré au début)
	SourceLevel float64 // dB re 1 µPa à 1 m au dernier pas (-Inf si arrêté)
}

// WhaleBody : l'état physique d'un cétacé.
type WhaleBody struct {
	ID      string
	Species string // clé dans Environment.Species
	Length  float64
	Pos     Vec2
	Heading float64
	Speed   float64
	State   string // état de comportement (clé de PropAbove5/15)
	Alive   bool

	RL            float64 // niveau de bruit reçu au dernier pas (dB re 1 µPa)
	Responding    bool    // en fuite à cause du bruit
	wasResponding bool
}

// Event : une collision tirée pendant la simulation (pour l'affichage et le journal).
type Event struct {
	Step     int
	Time     float64 // s depuis le début
	BoatID   string
	BoatType string
	WhaleID  string
	Species  string
	Pos      Vec2
	SpeedKn  float64
	Class    collision.SizeClass
	Lethal   bool
}

// SpeciesStats cumule pour chaque espèce les événements tirés et leur espérance.
type SpeciesStats struct {
	Encounters, Collisions, Deaths          int
	ExpEncounters, ExpCollisions, ExpDeaths float64 // ExpDeaths dépend de l'hypothèse de létalité choisie
	// Morts attendues avec chacune des deux hypothèses. On les calcule toujours
	// (c'est pareil pour les espèces couvertes par le GLM).
	ExpDeathsLow, ExpDeathsHigh float64
}

// Add ajoute les compteurs de o à s.
func (s *SpeciesStats) Add(o SpeciesStats) {
	s.Encounters += o.Encounters
	s.Collisions += o.Collisions
	s.Deaths += o.Deaths
	s.ExpEncounters += o.ExpEncounters
	s.ExpCollisions += o.ExpCollisions
	s.ExpDeaths += o.ExpDeaths
	s.ExpDeathsLow += o.ExpDeathsLow
	s.ExpDeathsHigh += o.ExpDeathsHigh
}

// Environment est partagé par tous les agents, avec un RWMutex sur les
// méthodes publiques. Pendant la perception tout le monde lit en même temps,
// pendant l'action chaque agent écrit seulement son propre corps, puis
// Resolve tourne seul.
type Environment struct {
	mu sync.RWMutex

	grid    *Grid
	species map[string]collision.Species
	objects []Object
	zones   []*RegulatedZone // les zones réglementées, gardées à part pour aller plus vite
	boats   map[string]*BoatBody
	whales  map[string]*WhaleBody

	Dt   float64 // durée d'un pas (s)
	step int
	rng  *rand.Rand // seulement utilisé dans Resolve (séquentiel), donc reproductible

	stats     map[string]*SpeciesStats // par espèce
	typeStats map[string]*SpeciesStats // par type de navire
	events    []Event

	// pour le bruit (voir noise.go)
	noise         []noiseSource
	noiseIdx      map[[2]int][]int
	noiseResponse bool
	noiseStats    map[string]*NoiseStats
	noiseMap      []float64
	noiseMapEvery int
	noiseMapN     int

	lethality collision.LethalityBound // hypothèse utilisée pour les tirages et ExpDeaths

	globalLimitKn float64 // vitesse max pour tous les navires partout (0 = pas de limite)
}

// SetLethality choisit l'hypothèse de létalité pour les espèces hors du GLM
// (tirages et ExpDeaths). À appeler avant Run. Les deux espérances
// ExpDeathsLow et ExpDeathsHigh sont quand même toujours calculées.
func (e *Environment) SetLethality(b collision.LethalityBound) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lethality = b
}

// New crée un environnement. Il faut un dt assez petit pour qu'un navire ne
// saute pas plus d'une cellule par pas (Validate le vérifie).
func New(grid *Grid, species map[string]collision.Species, dt float64, seed int64) *Environment {
	e := &Environment{grid: grid, species: species, Dt: dt,
		boats: map[string]*BoatBody{}, whales: map[string]*WhaleBody{},
		rng: rand.New(rand.NewSource(seed)), stats: map[string]*SpeciesStats{},
		typeStats: map[string]*SpeciesStats{}, noiseStats: map[string]*NoiseStats{},
		noiseIdx: map[[2]int][]int{}, noiseResponse: true}
	for name := range species {
		e.stats[name] = &SpeciesStats{}
		e.noiseStats[name] = &NoiseStats{}
	}
	return e
}

// --- Construction (avant Run) ---

func (e *Environment) SetObjects(objs []Object) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.objects, e.zones = objs, nil
	for _, o := range objs {
		if z, ok := o.(*RegulatedZone); ok {
			e.zones = append(e.zones, z)
		}
	}
}
func (e *Environment) AddBoat(b BoatBody) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if b.Type == "" {
		b.Type = "navette"
	}
	b.SoundOffset = soundOffset(b.ID, b.Type)
	e.boats[b.ID] = &b
	if e.typeStats[b.Type] == nil {
		e.typeStats[b.Type] = &SpeciesStats{}
	}
}
func (e *Environment) AddWhale(w WhaleBody) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.species[w.Species]; !ok {
		panic(fmt.Sprintf("espèce inconnue : %q", w.Species))
	}
	w.Alive = true
	e.whales[w.ID] = &w
}

// Validate vérifie que le pas de temps va avec la taille des cellules.
func (e *Environment) Validate(maxSpeed float64) error {
	if maxSpeed*e.Dt >= e.grid.CellSize {
		return fmt.Errorf("pas de temps trop grand : %.0f m parcourus par pas pour des cellules de %.0f m",
			maxSpeed*e.Dt, e.grid.CellSize)
	}
	return nil
}

// --- Perception (lecture) ---

func (e *Environment) Step() int { e.mu.RLock(); defer e.mu.RUnlock(); return e.step }
func (e *Environment) Time() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return float64(e.step) * e.Dt
}
func (e *Environment) Grid() *Grid                           { return e.grid } // ne change pas pendant la simulation
func (e *Environment) Species(name string) collision.Species { return e.species[name] }

func (e *Environment) Boat(id string) (BoatBody, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	b, ok := e.boats[id]
	if !ok {
		return BoatBody{}, false
	}
	return *b, true // on renvoie une copie pour que l'agent ne puisse rien modifier
}

func (e *Environment) Whale(id string) (WhaleBody, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	w, ok := e.whales[id]
	if !ok {
		return WhaleBody{}, false
	}
	return *w, true
}

// SetGlobalSpeedLimit met une vitesse max (en nœuds) pour tous les navires,
// partout (0 = pas de limite). À appeler entre deux pas.
func (e *Environment) SetGlobalSpeedLimit(kn float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.globalLimitKn = math.Max(0, kn)
}

// GlobalSpeedLimit renvoie la vitesse max imposée à tous les navires (0 = aucune).
func (e *Environment) GlobalSpeedLimit() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.globalLimitKn
}

// SpeedLimitAt renvoie la limite de vitesse la plus stricte au point p pour ce
// type de navire, en tenant compte de la limite générale et des zones.
func (e *Environment) SpeedLimitAt(p Vec2, vesselType string) (kn float64, ok bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.globalLimitKn > 0 {
		kn, ok = e.globalLimitKn, true
	}
	for _, z := range e.zones {
		if l, has := z.SpeedLimit(vesselType); has && (!ok || l < kn) && z.Contains(p) {
			kn, ok = l, true
		}
	}
	return
}

// NoFishingZones renvoie les zones où ce type de navire ne peut pas pêcher.
// Les zones ne changent jamais, donc l'agent peut garder la liste et s'en
// servir dans Deliberate.
func (e *Environment) NoFishingZones(vesselType string) []*RegulatedZone {
	e.mu.RLock()
	defer e.mu.RUnlock()
	var out []*RegulatedZone
	for _, z := range e.zones {
		if z.ForbidsFishing(vesselType) {
			out = append(out, z)
		}
	}
	return out
}

// FishingAllowed dit si p n'est dans aucune des zones données.
func FishingAllowed(p Vec2, noFishing []*RegulatedZone) bool {
	for _, z := range noFishing {
		if z.Contains(p) {
			return false
		}
	}
	return true
}

// Navigable : dans la grille, sur l'eau, et avec au moins minDepth m de fond.
// Pas de verrou : la grille ne change pas pendant la simulation.
func (e *Environment) Navigable(p Vec2, minDepth float64) bool {
	c, ok := e.grid.CellOf(p)
	return ok && e.grid.Depth(c) > minDepth
}

// --- Action (chaque agent ne modifie que son propre corps) ---

// UpdateBoat déplace le navire. Renvoie false si la position n'est pas valide.
func (e *Environment) UpdateBoat(id string, pos Vec2, heading, speed, cruise float64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	b, ok := e.boats[id]
	if !ok || !e.Navigable(pos, 0) {
		return false
	}
	b.Distance += b.Pos.Dist(pos)
	if speed < cruise-1e-9 {
		b.SlowTime += e.Dt
	}
	b.Pos, b.Heading, b.Speed = pos, heading, speed
	return true
}

// PlaceBoat met un navire à une position sans compter de distance, et l'arrête
// (vitesse nulle, donc pas de collision possible). Sert quand un navire entre
// dans la zone, ou pour le garer en dehors.
func (e *Environment) PlaceBoat(id string, pos Vec2, heading float64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	b, ok := e.boats[id]
	if !ok {
		return false
	}
	b.Pos, b.Heading, b.Speed = pos, heading, 0
	return true
}

// UpdateWhale déplace le cétacé. Renvoie false (sans bouger) si on sort de la
// grille ou si ce n'est pas assez profond. L'agent fera alors demi-tour.
func (e *Environment) UpdateWhale(id string, pos Vec2, heading, speed float64, state string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	w, ok := e.whales[id]
	if !ok || !w.Alive {
		return false
	}
	w.State = state
	if !e.Navigable(pos, 3) { // on exclut moins de 3 m de fond, comme dans l'article
		w.Speed = 0
		return false
	}
	w.Pos, w.Heading, w.Speed = pos, heading, speed
	return true
}

// --- Interactions (appelé par la simulation à chaque pas) ---

// Resolve applique le modèle de Blondin et al. (2025) à chaque couple navire /
// cétacé vivant dans la même cellule : on cumule l'espérance et on tire les
// événements. On parcourt tout dans l'ordre des identifiants pour avoir le
// même résultat avec la même graine, peu importe l'ordre des goroutines.
func (e *Environment) Resolve() []Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.step++

	boatsIn := map[Cell][]*BoatBody{}
	for _, id := range sortedKeys(e.boats) {
		b := e.boats[id]
		if c, ok := e.grid.CellOf(b.Pos); ok {
			boatsIn[c] = append(boatsIn[c], b)
		}
	}
	var newEvents []Event
	for _, id := range sortedKeys(e.whales) {
		w := e.whales[id]
		if !w.Alive {
			continue
		}
		c, ok := e.grid.CellOf(w.Pos)
		if !ok {
			continue
		}
		sp := e.species[w.Species]
		for _, b := range boatsIn[c] {
			if !w.Alive || b.Speed <= 0 {
				continue
			}
			pair := collision.Pair{VBoat: b.Speed, Class: b.Class, VWhale: w.Speed,
				WhaleLength: w.Length, Zone: w.State, BottomDepth: e.grid.Depth(c), CellArea: e.grid.CellArea(),
				Lethality: e.lethality}
			x := collision.Expect(sp, pair, e.Dt)      // espérance (indicateurs stables)
			o := collision.Step(e.rng, sp, pair, e.Dt) // tirage (ce qu'on voit à l'écran)
			d := SpeciesStats{ExpEncounters: x.Encounter, ExpCollisions: x.Collision, ExpDeaths: x.Death(e.lethality),
				ExpDeathsLow: x.DeathLow, ExpDeathsHigh: x.DeathHigh,
				Encounters: b2i(o.Encounter), Collisions: b2i(o.Collision), Deaths: b2i(o.Lethal)}
			e.stats[w.Species].Add(d)
			e.typeStats[b.Type].Add(d)
			if o.Collision {
				newEvents = append(newEvents, Event{Step: e.step, Time: float64(e.step) * e.Dt, BoatID: b.ID,
					BoatType: b.Type, WhaleID: w.ID, Species: w.Species, Pos: w.Pos,
					SpeedKn: b.Speed * collision.MsToKnots, Class: b.Class, Lethal: o.Lethal})
			}
			if o.Lethal {
				w.Alive, w.Speed = false, 0
			}
		}
	}
	e.events = append(e.events, newEvents...)
	e.accumulateNoiseLocked()
	e.rebuildNoiseLocked() // sources qui seront perçues au pas suivant
	if e.noiseMapEvery > 0 && e.step%e.noiseMapEvery == 0 {
		e.sampleNoiseMapLocked()
	}
	return newEvents
}

// --- Indicateurs ---

// Stats renvoie une copie des statistiques par espèce.
func (e *Environment) Stats() map[string]SpeciesStats {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return copyValues(e.stats)
}

func (e *Environment) Events() []Event {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]Event(nil), e.events...)
}

func (e *Environment) Boats() []BoatBody {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]BoatBody, 0, len(e.boats))
	for _, id := range sortedKeys(e.boats) {
		out = append(out, *e.boats[id])
	}
	return out
}

func (e *Environment) Whales() []WhaleBody {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]WhaleBody, 0, len(e.whales))
	for _, id := range sortedKeys(e.whales) {
		out = append(out, *e.whales[id])
	}
	return out
}

func (e *Environment) SpeciesNames() []string { return sortedKeys(e.species) }

// StatsByVesselType renvoie une copie des statistiques par type de navire.
func (e *Environment) StatsByVesselType() map[string]SpeciesStats {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return copyValues(e.typeStats)
}

// VesselTypes renvoie les types de navires présents, triés.
func (e *Environment) VesselTypes() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return sortedKeys(e.typeStats)
}

// copyValues copie une table de pointeurs en table de valeurs.
func copyValues[V any](m map[string]*V) map[string]V {
	out := make(map[string]V, len(m))
	for k, v := range m {
		out[k] = *v
	}
	return out
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
