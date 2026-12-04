package agents

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"

	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

// Profile : caractéristiques d'un type de navire. Ce sont des ordres de
// grandeur [H], à affiner avec les données AIS.
type Profile struct {
	Type                   string
	RouteType              string  // type des routes suivies (vide = Type)
	LengthMin, LengthMax   float64 // m, tirée au hasard entre les deux pour chaque navire
	SpeedMinKn, SpeedMaxKn float64 // vitesse de croisière, tirée pour chaque navire
	PortDwell              float64 // s, temps moyen à quai ou dans une zone (loi exponentielle)
	OutsideDwell           float64 // s, temps moyen passé dehors après être sorti par un bord
	ShuttleProb            float64 // proba de refaire la même ligne dans l'autre sens
	FishingTime            float64 // s, durée moyenne de pêche (seulement pour les pêcheurs)
	FishingSpeedKn         float64 // vitesse pendant la pêche
	StopMin, StopMax       float64 // pêcheurs : le lieu de pêche est entre ces fractions de la route
}

// routeType renvoie le type des routes que suit ce profil.
func (p Profile) routeType() string {
	if p.RouteType != "" {
		return p.RouteType
	}
	return p.Type
}

// Profiles par type. On garde les vitesses max sous 30 nœuds pour qu'un navire
// ne saute pas plus d'une cellule de 1 km en un pas de 60 s.
var Profiles = map[string]Profile{
	env.TypePassager: {Type: env.TypePassager, LengthMin: 80, LengthMax: 180, SpeedMinKn: 18, SpeedMaxKn: 30,
		PortDwell: 45 * 60, OutsideDwell: 6 * 3600, ShuttleProb: 0.9},
	env.TypeCargo: {Type: env.TypeCargo, LengthMin: 100, LengthMax: 250, SpeedMinKn: 12, SpeedMaxKn: 16,
		PortDwell: 12 * 3600, OutsideDwell: 12 * 3600},
	env.TypePetrolier: {Type: env.TypePetrolier, LengthMin: 100, LengthMax: 250, SpeedMinKn: 11, SpeedMaxKn: 14,
		PortDwell: 24 * 3600, OutsideDwell: 12 * 3600},
	env.TypePeche: {Type: env.TypePeche, LengthMin: 10, LengthMax: 30, SpeedMinKn: 8, SpeedMaxKn: 10,
		PortDwell: 12 * 3600, OutsideDwell: 12 * 3600, FishingTime: 6 * 3600, FishingSpeedKn: 3, StopMin: 0.3, StopMax: 1},
	// Petits bateaux sans AIS (moins de 12,2 m) : pêche artisanale et plaisance.
	// Ils prennent les routes de pêche mais restent près de la côte (entre 10 et
	// 40 % de la route) [H]. Leur nombre vient d'un facteur de correction (voir main).
	env.TypePetit: {Type: env.TypePetit, RouteType: env.TypePeche, LengthMin: 5, LengthMax: 12, SpeedMinKn: 6, SpeedMaxKn: 18,
		PortDwell: 16 * 3600, OutsideDwell: 12 * 3600, FishingTime: 4 * 3600, FishingSpeedKn: 2, StopMin: 0.1, StopMax: 0.4},
	env.TypeAutre: {Type: env.TypeAutre, LengthMin: 15, LengthMax: 60, SpeedMinKn: 8, SpeedMaxKn: 14,
		PortDwell: 3 * 3600, OutsideDwell: 6 * 3600},
}

type phase int

const (
	enRoute  phase = iota
	aQuai          // à quai ou au mouillage en zone
	horsZone       // sorti par un bord, il attend avant de revenir
	enPeche        // seulement pour les pêcheurs
)

func (p phase) String() string {
	return [...]string{"en route", "à quai", "hors zone", "en pêche"}[p]
}

// Vessel : comportement commun aux navires qui suivent les routes de leur type.
//
// Le cycle : il fait sa route, puis à l'arrivée il attend à quai (port ou zone)
// ou il sort de la zone (bord). Ensuite il choisit une nouvelle route de son
// type qui part de là où il est (en fonction du trafic annuel), et ainsi de suite.
type Vessel struct {
	simulation.BaseAgent

	Profile Profile
	routes  []env.Route // seulement les routes de son type
	rng     *rand.Rand
	length  float64
	cruise  float64 // m/s

	phase phase
	route env.Route // route en cours, dans le bon sens
	wp    int       // prochain point
	wait  float64   // s d'attente qui restent
	here  string    // extrémité où le navire est arrêté
	taken map[string]int

	// perception
	pos      env.Vec2
	limitKn  float64
	hasLimit bool
	dt       float64

	// décision
	nextPos     env.Vec2
	nextHeading float64
	nextSpeed   float64
	nextRef     float64 // vitesse de référence pour compter le temps ralenti
	teleport    bool
}

func newVessel(id string, p Profile, e *env.Environment, all []env.Route, seed int64) *Vessel {
	routes := env.RoutesOfType(all, p.routeType())
	if len(routes) == 0 {
		panic(fmt.Sprintf("aucune route de type %q pour %s", p.routeType(), id))
	}
	rng := newRNG(id, seed)
	v := &Vessel{BaseAgent: simulation.NewBaseAgent(id, e), Profile: p, routes: routes, rng: rng,
		length: p.LengthMin + rng.Float64()*(p.LengthMax-p.LengthMin),
		taken:  map[string]int{}}
	v.cruise = (p.SpeedMinKn + rng.Float64()*(p.SpeedMaxKn-p.SpeedMinKn)) / collision.MsToKnots

	// Au départ : une route tirée selon le trafic, un sens au hasard et une position au hasard dessus.
	r := v.pickWeighted(routes)
	if rng.Float64() < 0.5 {
		r = r.Reversed()
	}
	v.setRoute(r)
	pos, wp := pointAlong(r.Waypoints, rng.Float64())
	v.wp = wp
	e.AddBoat(env.BoatBody{ID: id, Type: p.Type, Length: v.length,
		Class: collision.ClassFromLength(v.length), Pos: pos, Heading: r.Waypoints[wp].Sub(pos).Angle()})
	return v
}

// Start lance la goroutine de l'agent.
func (v *Vessel) Start() { v.Run(v) }

func (v *Vessel) Percept(e *env.Environment) {
	body, _ := e.Boat(v.ID())
	v.pos = body.Pos
	v.limitKn, v.hasLimit = e.SpeedLimitAt(body.Pos, v.Profile.Type)
	v.dt = e.Dt
}

func (v *Vessel) Deliberate() {
	v.teleport = false
	v.nextPos, v.nextSpeed, v.nextRef = v.pos, 0, v.cruise
	switch v.phase {
	case aQuai, horsZone:
		v.wait -= v.dt
		if v.wait <= 0 {
			v.depart()
		}
	case enRoute:
		v.advance(v.speed())
	}
}

func (v *Vessel) Act(e *env.Environment) {
	if v.teleport || v.nextSpeed == 0 {
		e.PlaceBoat(v.ID(), v.nextPos, v.nextHeading) // immobile : pas de collision et pas compté comme ralenti
		return
	}
	if !e.UpdateBoat(v.ID(), v.nextPos, v.nextHeading, v.nextSpeed, v.nextRef) {
		// Point refusé (coin de terre à cause de la grille de 1 km) : on remet le
		// navire sur sa route plutôt que de le laisser bloqué.
		e.PlaceBoat(v.ID(), v.nextPos, v.nextHeading)
	}
}

// RoutesTaken renvoie combien de fois chaque route a été prise.
// À appeler après la simulation (pas de verrou).
func (v *Vessel) RoutesTaken() map[string]int { return v.taken }

// State renvoie l'état actuel (en route, à quai, hors zone, en pêche) et la
// route suivie. Pas de verrou : à appeler hors de Run ou entre deux pas.
func (v *Vessel) State() (string, string) { return v.phase.String(), v.route.Name }

// VesselType renvoie le type du navire.
func (v *Vessel) VesselType() string { return v.Profile.Type }

// speed : vitesse de croisière, limitée par la zone réglementée s'il y en a une.
func (v *Vessel) speed() float64 { return limitSpeed(v.cruise, v.limitKn, v.hasLimit) }

// advance fait avancer le navire le long de la route ; l'arrivée est gérée au dernier point.
func (v *Vessel) advance(speed float64) {
	pos, left := v.pos, speed*v.dt
	for left > 0 {
		target := v.route.Waypoints[v.wp]
		d := pos.Dist(target)
		if d > 0 {
			v.nextHeading = target.Sub(pos).Angle()
		}
		if d > left {
			pos = pos.Add(env.FromAngle(v.nextHeading).Scale(left))
			break
		}
		pos, left = target, left-d
		if v.wp == len(v.route.Waypoints)-1 {
			v.nextPos, v.nextSpeed = pos, speed
			v.arrive()
			return
		}
		v.wp++
	}
	v.nextPos, v.nextSpeed = pos, speed
}

func (v *Vessel) arrive() {
	v.here = v.route.To
	if v.route.ToKind == env.EndBord {
		v.phase, v.wait = horsZone, v.expo(v.Profile.OutsideDwell)
	} else {
		v.phase, v.wait = aQuai, v.expo(v.Profile.PortDwell)
	}
}

// depart choisit la prochaine route du type à partir de l'extrémité où il est.
func (v *Vessel) depart() {
	var next env.Route
	switch {
	case v.phase == horsZone:
		// Nouveau navire qui arrive dans la zone : il lui faut une route qui part d'un bord.
		cands := v.routesFrom(func(_, kind string) bool { return kind == env.EndBord })
		if len(cands) == 0 {
			cands = v.routes
		}
		next = v.pickWeighted(cands)
	case v.rng.Float64() < v.Profile.ShuttleProb:
		next = v.route.Reversed() // ligne régulière : il fait le retour
	default:
		cands := v.routesFrom(func(name, _ string) bool { return name == v.here })
		if len(cands) == 0 {
			next = v.route.Reversed()
		} else {
			next = v.pickWeighted(cands)
		}
	}
	v.setRoute(next)
	start := next.Waypoints[0]
	v.teleport = start.Dist(v.pos) > 1 // il réapparaît ailleurs (entrée par un bord)
	v.nextPos, v.nextHeading = start, next.Waypoints[1].Sub(start).Angle()
}

// routesFrom renvoie les routes du type qui partent d'une extrémité qui
// vérifie at (nom, nature), en retournant celles qui y arrivent.
func (v *Vessel) routesFrom(at func(name, kind string) bool) []env.Route {
	var out []env.Route
	for _, r := range v.routes {
		if at(r.From, r.FromKind) {
			out = append(out, r)
		} else if at(r.To, r.ToKind) {
			out = append(out, r.Reversed())
		}
	}
	return out
}

func (v *Vessel) setRoute(r env.Route) {
	v.route, v.wp, v.phase = r, 1, enRoute
	v.taken[r.Name]++
}

func (v *Vessel) pickWeighted(rs []env.Route) env.Route {
	total := 0.0
	for _, r := range rs {
		total += math.Max(r.TripsPerYear, 1)
	}
	u := v.rng.Float64() * total
	for _, r := range rs {
		if u -= math.Max(r.TripsPerYear, 1); u <= 0 {
			return r
		}
	}
	return rs[len(rs)-1]
}

func (v *Vessel) expo(mean float64) float64 { return -mean * math.Log(1-v.rng.Float64()) }

// pointAlong renvoie le point à la fraction f de la polyligne et l'indice du
// point de passage suivant.
func pointAlong(pts []env.Vec2, f float64) (env.Vec2, int) {
	total := 0.0
	for i := 1; i < len(pts); i++ {
		total += pts[i-1].Dist(pts[i])
	}
	left := f * total
	for i := 1; i < len(pts); i++ {
		d := pts[i-1].Dist(pts[i])
		if left <= d {
			if d == 0 {
				return pts[i], i
			}
			return pts[i-1].Lerp(pts[i], left/d), i
		}
		left -= d
	}
	return pts[len(pts)-2], len(pts) - 1
}

// FleetSize estime combien il faut de navires d'un type pour faire le trafic
// annuel de ses routes (loi de Little : N = débit x durée d'un cycle).
func FleetSize(p Profile, all []env.Route) float64 {
	v := (p.SpeedMinKn + p.SpeedMaxKn) / 2 / collision.MsToKnots
	total := 0.0
	for _, r := range env.RoutesOfType(all, p.routeType()) {
		if p.FishingTime > 0 { // une sortie de pêche = aller et retour sur environ 65 % de la route
			total += r.TripsPerYear / 2 * (1.3*r.Length()/v + p.FishingTime + p.PortDwell)
			continue
		}
		dwell := p.PortDwell
		if r.ToKind == env.EndBord {
			dwell = p.OutsideDwell
		}
		total += r.TripsPerYear * (r.Length()/v + dwell)
	}
	return total / (365 * 86400)
}

// FishingBoat : sort de son port sur une route de pêche, s'arrête sur un lieu
// de pêche (entre 30 % et 100 % de la route), pêche lentement autour, puis
// rentre à son port.
type FishingBoat struct {
	*Vessel
	homeRoute env.Route
	spot      env.Vec2
	spotWp    int
	stopAt    float64 // fraction de la route où pêcher
	fishLeft  float64
	headingF  float64
	noFish    []*env.RegulatedZone // zones où la pêche est interdite (perçues, elles ne changent pas)
}

// NewFishingBoat crée un pêcheur (type peche). Les petits bateaux sans AIS
// (type petit) font pareil, avec un autre profil : voir NewVesselOfType.
func NewFishingBoat(id string, e *env.Environment, routes []env.Route, seed int64) *FishingBoat {
	return newFishingBoat(id, Profiles[env.TypePeche], e, routes, seed)
}

func newFishingBoat(id string, p Profile, e *env.Environment, routes []env.Route, seed int64) *FishingBoat {
	f := &FishingBoat{Vessel: newVessel(id, p, e, routes, seed)}
	f.noFish = e.NoFishingZones(p.Type) // perception de départ, avant le premier planTrip
	// Port d'attache : la sortie part du port si la route en a un.
	if r := f.route; r.FromKind != env.EndPort && r.ToKind == env.EndPort {
		f.route, f.wp = r.Reversed(), len(r.Waypoints)-f.wp
	}
	f.planTrip()
	return f
}

// Start doit être redéfini : celui de Vessel appellerait les méthodes de Vessel.
func (f *FishingBoat) Start() { f.Run(f) }

// FishingSpot renvoie le lieu de pêche de la sortie en cours (pas de verrou).
func (f *FishingBoat) FishingSpot() env.Vec2 { return f.spot }

func (f *FishingBoat) planTrip() {
	f.homeRoute = f.route
	p := f.Profile
	// Lieu de pêche en dehors des zones interdites (réserves intégrales). On
	// essaie 20 fois au plus, sinon on garde le dernier.
	for try := 0; try < 20; try++ {
		f.stopAt = p.StopMin + (p.StopMax-p.StopMin)*f.rng.Float64()
		f.spot, f.spotWp = pointAlong(f.route.Waypoints, f.stopAt)
		if env.FishingAllowed(f.spot, f.noFish) {
			return
		}
	}
}

// Percept ajoute à celui de Vessel les zones où la pêche est interdite. On les
// lit ici pour que Deliberate (qui peut préparer une sortie) n'ait pas à
// toucher à l'environnement.
func (f *FishingBoat) Percept(e *env.Environment) {
	f.Vessel.Percept(e)
	f.noFish = e.NoFishingZones(f.Profile.Type)
}

// Deliberate remplace celui de Vessel pour gérer la pêche.
func (f *FishingBoat) Deliberate() {
	v := f.Vessel
	switch {
	case v.phase == enRoute && v.route.Name == f.homeRoute.Name && v.route.From == f.homeRoute.From && v.wp >= f.spotWp &&
		v.pos.Dist(f.spot) <= v.speed()*v.dt:
		// Arrivé sur le lieu de pêche
		v.teleport = false
		v.nextPos, v.nextSpeed, v.nextRef = f.spot, v.pos.Dist(f.spot)/v.dt, v.cruise
		v.phase = enPeche
		f.fishLeft = v.expo(v.Profile.FishingTime)
		f.headingF = v.rng.Float64() * 2 * math.Pi
	case v.phase == enPeche:
		f.fish()
	default:
		before := v.phase
		v.Deliberate()
		if before != enRoute && v.phase == enRoute { // nouvelle sortie
			f.planTrip()
		}
	}
}

func (f *FishingBoat) fish() {
	v := f.Vessel
	v.teleport = false
	f.fishLeft -= v.dt
	if f.fishLeft <= 0 {
		// Retour au port : du lieu de pêche jusqu'au début de la route.
		back := f.homeRoute.Reversed()
		n := len(f.homeRoute.Waypoints)
		pts := []env.Vec2{v.pos, f.spot}
		pts = append(pts, back.Waypoints[n-f.spotWp:]...)
		back.Waypoints = pts
		v.setRoute(back)
		v.Deliberate()
		return
	}
	// Pêche : il tourne lentement au hasard et revient vers le lieu de pêche s'il s'en éloigne de plus de 3 km.
	f.headingF += 0.4 * v.rng.NormFloat64()
	if v.pos.Dist(f.spot) > 3000 {
		f.headingF = f.spot.Sub(v.pos).Angle()
	}
	s := v.Profile.FishingSpeedKn / collision.MsToKnots
	v.nextHeading = f.headingF
	v.nextPos = v.pos.Add(env.FromAngle(f.headingF).Scale(s * v.dt))
	v.nextSpeed, v.nextRef = s, s
}

// Act remplace celui de Vessel : si le déplacement de pêche est refusé
// (terre), le bateau fera demi-tour au pas suivant.
func (f *FishingBoat) Act(e *env.Environment) {
	v := f.Vessel
	if v.phase == enPeche {
		if !e.UpdateBoat(v.ID(), v.nextPos, v.nextHeading, v.nextSpeed, v.nextRef) {
			f.headingF += math.Pi
		}
		return
	}
	v.Act(e)
}

// NewVesselOfType crée l'agent d'un type de navire. Passagers (ferries,
// croisières), cargos, pétroliers et « autres » (remorqueurs, pilotes...) ne
// diffèrent que par leur profil : c'est un Vessel. Les pêcheurs et les petits
// bateaux sans AIS s'arrêtent pour pêcher : c'est un FishingBoat.
func NewVesselOfType(vesselType, id string, e *env.Environment, routes []env.Route, seed int64) simulation.Agent {
	p, ok := Profiles[vesselType]
	if !ok {
		panic("type de navire inconnu : " + vesselType)
	}
	if p.FishingTime > 0 {
		return newFishingBoat(id, p, e, routes, seed)
	}
	return newVessel(id, p, e, routes, seed)
}

// newRNG : générateur propre à un agent, tiré de la graine et de son identifiant
// (mêmes tirages quel que soit l'ordre de création des agents).
func newRNG(id string, seed int64) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte(id))
	return rand.New(rand.NewSource(seed ^ int64(h.Sum64())))
}

// limitSpeed plafonne v (m/s) à la limite perçue (nœuds), s'il y en a une.
func limitSpeed(v, limitKn float64, has bool) float64 {
	if has {
		return math.Min(v, limitKn/collision.MsToKnots)
	}
	return v
}
