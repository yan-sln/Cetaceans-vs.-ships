package agents

import (
	"math"
	"math/rand"
	"sort"

	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

// WWProfile : paramètres des bateaux d'observation des cétacés. Les règles
// viennent du Decreto 178/2000 (Canaries) et du RD 1727/2007 (Espagne),
// voir docs/sources/SOURCES.md [S29]-[S32].
type WWProfile struct {
	LengthMin, LengthMax       float64   // m, du voilier de 10 m au catamaran de 30 m [H]
	TransitKnMin, TransitKnMax float64   // vitesse de transit [H]
	ObsKn                      float64   // vitesse max à moins de 300 m des animaux : 4 nœuds [S30]
	ApproachDist               float64   // m, rayon où la vitesse est limitée : 300 m [S30]
	MinDist                    float64   // m, distance minimale : 60 m [S29][S30]
	Standoff                   float64   // m, distance à laquelle on veut observer (plus que MinDist) [H]
	MaxWatch                   float64   // s, on reste au plus 30 min sur un groupe [S29]
	Detection                  float64   // m, distance de repérage (vigie, radio entre bateaux) [H]
	PDetect                    float64   // proba de repérer à chaque pas un animal en surface dans le rayon [H]
	TourMin, TourMax           float64   // s, une sortie dure 2 à 3 h [S31]
	Departures                 []float64 // heures des départs (heure locale, t = 0 à minuit) [S31]
	PDepart                    float64   // proba qu'un départ prévu ait vraiment lieu (réservations, météo) [H]
	SearchMin, SearchMax       float64   // m, distance du port à la zone de recherche (4-5 km au large [S31]) [H]
}

// Observation : profil par défaut (sud-ouest de Tenerife).
var Observation = WWProfile{
	LengthMin: 10, LengthMax: 30, TransitKnMin: 8, TransitKnMax: 14,
	ObsKn: 4, ApproachDist: 300, MinDist: 60, Standoff: 100, MaxWatch: 30 * 60,
	Detection: 3000, PDetect: 0.2,
	TourMin: 2 * 3600, TourMax: 3 * 3600, Departures: []float64{10, 12.5, 15.5}, PDepart: 0.8,
	SearchMin: 3000, SearchMax: 12000,
}

type wwPhase int

const (
	wwQuai wwPhase = iota
	wwRecherche
	wwApproche
	wwObservation
	wwRetour
)

func (p wwPhase) String() string {
	return [...]string{"à quai", "recherche", "approche", "observation", "retour"}[p]
}

// seenWhale : un cétacé vu (position, et proba qu'il soit visible en surface).
type seenWhale struct {
	id      string
	pos     env.Vec2
	surface float64
}

// WhaleWatchingBoat : bateau d'observation des cétacés. Il n'est pas dans les
// cartes AIS (la plupart n'ont pas d'AIS), on l'ajoute d'après le nombre de
// licences.
//
// Une sortie se passe comme ça : il part du port et va chercher vers une zone
// au large. Quand il repère un cétacé en surface, il s'en approche (4 nœuds
// max à moins de 300 m), l'observe vers 100 m pendant 30 min au plus, sans
// jamais passer sous 60 m (sinon il coupe le moteur). Ensuite il cherche un
// autre animal, ou rentre si la sortie est finie. Il n'observe pas deux fois
// le même animal dans une sortie.
//
// C'est le seul navire qui va vers les cétacés, d'où son intérêt pour le
// risque de collision.
type WhaleWatchingBoat struct {
	simulation.BaseAgent

	P       WWProfile
	Port    string
	home    env.Vec2
	rng     *rand.Rand
	length  float64
	transit float64 // m/s

	phase     wwPhase
	nextDep   float64 // s, prochain départ
	tourEnd   float64 // s, fin prévue de la sortie
	search    env.Vec2
	target    string
	watchLeft float64
	watched   map[string]bool // animaux déjà vus pendant cette sortie
	Tours     int             // nombre de sorties
	Sightings int             // nombre d'observations
	ToursOK   int             // sorties où on a vu au moins un animal
	tourVu    bool

	// perception
	grid     *env.Grid
	pos      env.Vec2
	now, dt  float64
	limitKn  float64
	hasLimit bool
	whales   []seenWhale

	// décision
	nextPos     env.Vec2
	nextHeading float64
	nextSpeed   float64
}

// NewWhaleWatchingBoat crée le bateau à quai dans le port donné (recalé sur
// la cellule navigable la plus proche).
func NewWhaleWatchingBoat(id string, e *env.Environment, port env.Port, p WWProfile, seed int64) *WhaleWatchingBoat {
	rng := newRNG(id, seed)
	home, ok := e.Grid().NearestNavigable(port.Pos, 2, 5)
	if !ok {
		panic("port d'observation hors de l'eau : " + port.Name)
	}
	b := &WhaleWatchingBoat{BaseAgent: simulation.NewBaseAgent(id, e), P: p, Port: port.Name, home: home, rng: rng,
		length: p.LengthMin + rng.Float64()*(p.LengthMax-p.LengthMin), watched: map[string]bool{}}
	b.transit = (p.TransitKnMin + rng.Float64()*(p.TransitKnMax-p.TransitKnMin)) / collision.MsToKnots
	b.nextDep = b.scheduleAfter(e.Time())
	e.AddBoat(env.BoatBody{ID: id, Type: env.TypeObservation, Length: b.length,
		Class: collision.ClassFromLength(b.length), Pos: home})
	return b
}

func (b *WhaleWatchingBoat) Start() { b.Run(b) }

// State renvoie la phase actuelle (pas de verrou, à appeler hors de Run).
func (b *WhaleWatchingBoat) State() string { return b.phase.String() }

func (b *WhaleWatchingBoat) Percept(e *env.Environment) {
	body, _ := e.Boat(b.ID())
	b.grid, b.pos, b.now, b.dt = e.Grid(), body.Pos, e.Time(), e.Dt
	b.limitKn, b.hasLimit = e.SpeedLimitAt(body.Pos, env.TypeObservation)
	b.whales = b.whales[:0]
	if b.phase == wwQuai || b.phase == wwRetour {
		return
	}
	for _, w := range e.Whales() { // triés par identifiant, pour que ce soit reproductible
		if !w.Alive || w.Pos.Dist(b.pos) > b.P.Detection {
			continue
		}
		sp := e.Species(w.Species)
		surf, ok := sp.PropAbove5[w.State]
		if !ok {
			surf = 0.5
		}
		b.whales = append(b.whales, seenWhale{id: w.ID, pos: w.Pos, surface: surf})
	}
}

func (b *WhaleWatchingBoat) Deliberate() {
	b.nextPos, b.nextHeading, b.nextSpeed = b.pos, 0, 0
	switch b.phase {
	case wwQuai:
		if b.now >= b.nextDep {
			b.phase, b.Tours = wwRecherche, b.Tours+1
			b.tourEnd = b.now + b.P.TourMin + b.rng.Float64()*(b.P.TourMax-b.P.TourMin)
			b.watched, b.tourVu = map[string]bool{}, false
			b.search = b.searchPoint(b.home, b.P.SearchMin, b.P.SearchMax)
		}
		return
	case wwRetour:
		if b.pos.Dist(b.home) <= b.transit*b.dt {
			b.nextPos, b.phase = b.home, wwQuai
			b.nextDep = b.scheduleAfter(b.now)
			return
		}
		b.move(b.home, b.speed(b.transit))
		return
	}
	// En mer : il faut rentrer à temps (on garde 10 % de marge).
	if b.now+1.1*b.pos.Dist(b.home)/b.transit >= b.tourEnd {
		b.phase, b.target = wwRetour, ""
		b.move(b.home, b.speed(b.transit))
		return
	}
	switch b.phase {
	case wwRecherche:
		if w, ok := b.spot(); ok {
			b.phase, b.target = wwApproche, w
			b.approach()
			return
		}
		if b.pos.Dist(b.search) < 500 {
			b.search = b.searchPoint(b.pos, 1000, 5000)
		}
		b.move(b.search, b.speed(b.transit))
	case wwApproche, wwObservation:
		b.approach()
	}
}

// spot : repère un animal en surface qu'on n'a pas encore vu (le plus proche
// parmi ceux repérés à ce pas).
func (b *WhaleWatchingBoat) spot() (string, bool) {
	best, bestD := "", math.Inf(1)
	for _, w := range b.whales {
		if b.watched[w.id] {
			continue
		}
		if b.rng.Float64() < b.P.PDetect*w.surface {
			if d := w.pos.Dist(b.pos); d < bestD {
				best, bestD = w.id, d
			}
		}
	}
	return best, best != ""
}

// approach : on s'approche de l'animal visé puis on l'observe, en respectant les règles.
func (b *WhaleWatchingBoat) approach() {
	var w *seenWhale
	for k := range b.whales {
		if b.whales[k].id == b.target {
			w = &b.whales[k]
		}
	}
	if w == nil { // on l'a perdu de vue
		b.endWatch()
		b.move(b.search, b.speed(b.transit))
		return
	}
	d := w.pos.Dist(b.pos)
	if b.phase == wwApproche && d <= b.P.Standoff+20 {
		b.phase, b.watchLeft = wwObservation, b.P.MaxWatch
		if !b.tourVu {
			b.tourVu, b.ToursOK = true, b.ToursOK+1
		}
		b.Sightings++
	}
	if b.phase == wwObservation {
		b.watchLeft -= b.dt
		if b.watchLeft <= 0 {
			b.endWatch()
			b.search = b.searchPoint(b.pos, 1000, 5000)
			b.move(b.search, b.speed(b.transit))
			return
		}
	}
	if d < b.P.MinDist { // animal trop près : on coupe le moteur
		b.nextHeading = w.pos.Sub(b.pos).Angle()
		return
	}
	// Point visé : à Standoff de l'animal, du côté du bateau.
	goal := w.pos.Add(b.pos.Sub(w.pos).Scale(b.P.Standoff / math.Max(d, 1)))
	v := b.transit
	if d <= b.P.ApproachDist+b.transit*b.dt {
		v = b.P.ObsKn / collision.MsToKnots
	}
	v = math.Min(v, b.pos.Dist(goal)/b.dt) // pour ne pas dépasser le point visé
	b.move(goal, b.speed(v))
}

func (b *WhaleWatchingBoat) endWatch() {
	b.watched[b.target] = true
	b.phase, b.target = wwRecherche, ""
}

func (b *WhaleWatchingBoat) speed(v float64) float64 { return limitSpeed(v, b.limitKn, b.hasLimit) }

// move avance vers goal, et contourne la terre en essayant d'autres caps.
func (b *WhaleWatchingBoat) move(goal env.Vec2, v float64) {
	step := math.Min(v*b.dt, b.pos.Dist(goal))
	if step <= 0 {
		return
	}
	h0 := goal.Sub(b.pos).Angle()
	for _, dh := range []float64{0, 0.5, -0.5, 1, -1, 1.5, -1.5, 2.5, -2.5} {
		h := h0 + dh
		p := b.pos.Add(env.FromAngle(h).Scale(step))
		if b.grid.SegmentNavigable(b.pos, p, 2) {
			b.nextPos, b.nextHeading, b.nextSpeed = p, h, step/b.dt
			return
		}
	}
}

func (b *WhaleWatchingBoat) Act(e *env.Environment) {
	if b.nextSpeed == 0 {
		e.PlaceBoat(b.ID(), b.nextPos, b.nextHeading) // à quai ou moteur coupé : pas de risque
		return
	}
	if !e.UpdateBoat(b.ID(), b.nextPos, b.nextHeading, b.nextSpeed, b.transit) {
		e.PlaceBoat(b.ID(), b.pos, b.nextHeading)
	}
}

// searchPoint tire un point en eau profonde (plus de 100 m), qu'on peut
// rejoindre en ligne droite, entre dMin et dMax de from.
func (b *WhaleWatchingBoat) searchPoint(from env.Vec2, dMin, dMax float64) env.Vec2 {
	for try := 0; try < 50; try++ {
		p := from.Add(env.FromAngle(b.rng.Float64() * 2 * math.Pi).Scale(dMin + b.rng.Float64()*(dMax-dMin)))
		if c, ok := b.grid.CellOf(p); ok && b.grid.Depth(c) > 100 && b.grid.SegmentNavigable(from, p, 2) {
			return p
		}
	}
	return from
}

// scheduleAfter renvoie l'heure du prochain vrai départ après t.
func (b *WhaleWatchingBoat) scheduleAfter(t float64) float64 {
	deps := append([]float64(nil), b.P.Departures...)
	sort.Float64s(deps)
	day := math.Floor(t / 86400)
	for d := day; d < day+60; d++ {
		for _, hr := range deps {
			if s := d*86400 + hr*3600; s > t && b.rng.Float64() < b.P.PDepart {
				return s
			}
		}
	}
	return math.Inf(1)
}
