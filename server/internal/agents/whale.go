package agents

import (
	"math"
	"math/rand"
	"sort"

	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

// Whale : un cétacé. Il avance en marche aléatoire corrélée et change d'état
// (chaîne de Markov qui respecte le budget-temps de l'espèce).
//
// Habitat : s'il veut aller dans une cellule moins dense, on accepte le
// déplacement avec la probabilité densité_nouvelle / densité_actuelle
// (comme Metropolis). Sinon il reste là et fait demi-tour. Comme ça les
// animaux finissent répartis comme la carte de densité, sans tous s'entasser
// au maximum.
//
// Bruit : chaque animal tire son propre seuil à la création. Si le bruit des
// navires dépasse ce seuil, il fuit (dans le sens opposé aux navires, plus
// vite, sans s'occuper de l'habitat) pendant au moins FleeMin. Pas de
// réaction dans les états où il ignore les navires (repos du cachalot, repos
// de nuit du rorqual de Bryde).
type Whale struct {
	simulation.BaseAgent

	species string
	params  collision.Species
	rng     *rand.Rand // propre à l'agent

	// paramètres de comportement [H], à calibrer
	MeanStateDuration float64 // s, durée moyenne d'un état (1 h par défaut)
	TurnSD            float64 // rad, bruit sur le cap à chaque pas (0,3 par défaut)

	// état interne
	state     string
	speed     float64
	blocked   bool
	threshold float64 // seuil individuel de réaction au bruit
	fleeUntil float64 // s, fin de la fuite en cours
	fleeing   bool
	Responses int // nombre de fuites déclenchées

	// perception
	pos     env.Vec2
	heading float64
	alive   bool
	habitat *env.Grid // carte de densité perçue (lecture seule)
	dt      float64
	now     float64
	rl      float64  // niveau de bruit reçu
	away    env.Vec2 // direction pour s'éloigner des navires
	react   bool     // réaction au bruit activée

	// décision
	nextPos     env.Vec2
	nextHeading float64
	nextSpeed   float64
}

// NewWhale crée l'agent et son corps, avec une longueur tirée selon l'espèce.
// Avec la même seed on retrouve les mêmes tirages.
func NewWhale(id, species string, e *env.Environment, pos env.Vec2, seed int64) *Whale {
	rng := newRNG(id, seed)
	p := e.Species(species)
	w := &Whale{BaseAgent: simulation.NewBaseAgent(id, e), species: species, params: p, rng: rng,
		MeanStateDuration: 3600, TurnSD: 0.3}
	w.state = w.drawState()
	w.speed = w.drawSpeed()
	w.threshold = math.Inf(1)
	if p.NoiseThresholdMean > 0 {
		w.threshold = p.NoiseThresholdMean + p.NoiseThresholdSD*rng.NormFloat64()
	}
	length := math.Max(0.5*p.LengthMean, p.LengthMean+p.LengthSD*rng.NormFloat64())
	heading := rng.Float64() * 2 * math.Pi
	e.AddWhale(env.WhaleBody{ID: id, Species: species, Length: length, Pos: pos,
		Heading: heading, Speed: w.speed, State: w.state})
	return w
}

func (w *Whale) Start() { w.Run(w) }

func (w *Whale) Percept(e *env.Environment) {
	body, _ := e.Whale(w.ID())
	w.pos, w.heading, w.alive = body.Pos, body.Heading, body.Alive
	w.habitat = e.Grid()
	w.dt, w.now = e.Dt, e.Time()
	w.rl, w.away = e.NoiseAt(w.pos)
	w.react = e.NoiseResponse()
}

// ForceState impose l'état (pour les tests et les scénarios).
func (w *Whale) ForceState(s string) { w.state = s }

func (w *Whale) Deliberate() {
	if !w.alive {
		return
	}
	// 1) Changement d'état avec une proba dt / durée moyenne. Le nouvel état
	// est tiré selon le budget-temps, donc à la longue on retombe dessus.
	if w.rng.Float64() < w.dt/w.MeanStateDuration {
		w.state = w.drawState()
		w.speed = w.drawSpeed()
	}
	// 2) Bruit des navires : on lance ou on prolonge une fuite.
	wasFleeing := w.fleeing
	if w.react && !w.params.Unresponsive[w.state] && w.rl >= w.threshold {
		w.fleeUntil = w.now + w.params.FleeMin
	}
	w.fleeing = w.react && w.now < w.fleeUntil
	if w.fleeing && !wasFleeing {
		w.Responses++
	}
	if w.fleeing {
		h := w.heading
		if w.away.Norm() > 0 {
			h = w.away.Angle() + 0.3*w.rng.NormFloat64()
		}
		if w.blocked { // côte ou haut-fond : on longe l'obstacle
			h = w.heading + math.Pi/2*float64(1-2*w.rng.Intn(2))
			w.blocked = false
		}
		v := math.Max(w.speed, w.params.FleeSpeed)
		w.nextHeading, w.nextPos, w.nextSpeed = h, w.pos.Add(env.FromAngle(h).Scale(v*w.dt)), v
		return
	}

	// 3) Cap : on garde à peu près le même, avec du bruit, demi-tour si bloqué
	h := w.heading + w.TurnSD*w.rng.NormFloat64()
	if w.blocked {
		h = w.heading + math.Pi + 0.5*w.rng.NormFloat64()
		w.blocked = false
	}
	next := w.pos.Add(env.FromAngle(h).Scale(w.speed * w.dt))

	// 4) On accepte ou non selon la densité
	cur, _ := w.habitat.CellOf(w.pos)
	nxt, ok := w.habitat.CellOf(next)
	if ok && nxt != cur {
		rhoCur, rhoNew := w.habitat.Density(w.species, cur), w.habitat.Density(w.species, nxt)
		if rhoNew < rhoCur && w.rng.Float64() >= rhoNew/rhoCur {
			next, h = w.pos, h+math.Pi // refusé : il reste là et repart dans l'autre sens
		}
	}
	w.nextHeading, w.nextPos, w.nextSpeed = h, next, w.speed
}

func (w *Whale) Act(e *env.Environment) {
	if !w.alive {
		return
	}
	if !e.UpdateWhale(w.ID(), w.nextPos, w.nextHeading, w.nextSpeed, w.state) {
		w.blocked = true
	}
	e.ReportNoise(w.ID(), w.rl, w.fleeing)
}

// drawState tire un état selon le budget-temps (états triés pour que ce soit reproductible).
func (w *Whale) drawState() string {
	states := make([]string, 0, len(w.params.StateBudget))
	for s := range w.params.StateBudget {
		states = append(states, s)
	}
	sort.Strings(states)
	if len(states) == 0 { // espèce sans budget (comme la baleine franche) : on prend le premier état
		for s := range w.params.PropAbove5 {
			states = append(states, s)
		}
		sort.Strings(states)
		return states[0]
	}
	u, acc := w.rng.Float64(), 0.0
	for _, s := range states {
		acc += w.params.StateBudget[s]
		if u < acc {
			return s
		}
	}
	return states[len(states)-1]
}

// drawSpeed tire une vitesse de nage dans la Weibull de l'espèce.
func (w *Whale) drawSpeed() float64 {
	return w.params.SpeedScale * math.Pow(-math.Log(1-w.rng.Float64()), 1/w.params.SpeedShape)
}
