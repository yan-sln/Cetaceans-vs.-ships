package simulation

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"server/internal/collision"
	"server/internal/env"
)

// États de la simulation, comme dans l'API REST et le WebSocket
// (voir contracts/openapi.yaml).
type State string

const (
	Pret    State = "ready"
	EnCours State = "running"
	EnPause State = "paused"
	Arrete  State = "stopped"
	Termine State = "finished"
)

// World : le monde prêt à simuler (environnement, agents, objets passifs).
// En pratique il est fait par scenario.Build.
type World struct {
	Env     *env.Environment
	Agents  []Agent
	Objects []env.Object
	Routes  []env.Route // affichées dans QGIS (envoyées dans le snapshot)
}

// WorldFactory crée un monde neuf, au lancement et à chaque Restart.
type WorldFactory func() (*World, error)

// RuntimeConfig : durée et vitesse de la simulation pilotée par l'API.
type RuntimeConfig struct {
	MaxStep                 int           // nombre de pas avant de passer en finished (0 ou moins : pas de limite)
	StepsPerSecond          float64       // pas faits par seconde réelle (10 par défaut)
	PublishInterval         time.Duration // intervalle minimal d'envoi WS (0 = chaque pas)
	CetaceanPublishInterval time.Duration // intervalle minimal pour les mouvements de cétacés (0 = idem PublishInterval)
}

// Coordinates : position en WGS84 envoyée au plugin QGIS.
type Coordinates struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

// EntityDTO : un navire ou un cétacé dans les messages WebSocket.
type EntityDTO struct {
	ID          string         `json:"id"`
	EntityType  string         `json:"entity_type"` // "ship" ou "cetacean"
	Revision    int64          `json:"revision"`
	Coordinates Coordinates    `json:"coordinates"`
	Rotation    float64        `json:"rotation"` // en degrés, 0 = nord, 90 = est
	Extra       map[string]any `json:"extra"`
}

// RouteDTO : une route. On donne les points de deux façons : waypoints (des
// objets) et coordinates ([longitude, latitude]), c'est celle que lit le plugin.
type RouteDTO struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	VesselType  string        `json:"vessel_type"`
	Waypoints   []Coordinates `json:"waypoints"`
	Coordinates [][2]float64  `json:"coordinates"`
}

// CollisionDTO : une collision tirée pendant la simulation (message "collision").
type CollisionDTO struct {
	ID             string         `json:"id"`
	ShipID         string         `json:"ship_id"`
	CetaceanID     string         `json:"cetacean_id"`
	SimulationTime float64        `json:"simulation_time"`
	Fatal          bool           `json:"fatal"`
	Coordinates    Coordinates    `json:"coordinates"`
	Extra          map[string]any `json:"extra"`
}

// StatsDTO : indicateurs cumulés d'une espèce ou d'un type de navire.
// Les expected_* sont des espérances (somme des probabilités), qui bougent
// peu d'une graine à l'autre. collisions et deaths sont les tirages.
type StatsDTO struct {
	ExpectedEncounters float64 `json:"expected_encounters"`
	ExpectedCollisions float64 `json:"expected_collisions"`
	ExpectedDeaths     float64 `json:"expected_deaths"`
	Collisions         int     `json:"collisions"`
	Deaths             int     `json:"deaths"`
}

const (
	MinStepsPerSecond = 1.0
	MaxStepsPerSecond = 200.0
)

func stepInterval(sps float64) time.Duration {
	return max(time.Millisecond, time.Duration(float64(time.Second)/sps))
}

// StatisticsDTO : indicateurs envoyés avec les messages "simulation_status".
type StatisticsDTO struct {
	Species          map[string]StatsDTO `json:"species"`
	VesselTypes      map[string]StatsDTO `json:"vessel_types"`
	Total            StatsDTO            `json:"total"`
	ShipSpeedLimitKn float64             `json:"ship_speed_limit_kn"` // 0 = pas de limite
	StepsPerSecond   float64             `json:"steps_per_second"`    // cadence cible (pas/s)
}

// Message WebSocket : snapshot, entity_updates, simulation_status ou collision.
type Message struct {
	Type           string         `json:"type"`
	SimulationTime float64        `json:"simulation_time"` // toujours présent, même à 0
	State          State          `json:"state,omitempty"`
	Entities       []EntityDTO    `json:"entities,omitempty"`
	Routes         []RouteDTO     `json:"routes,omitempty"`
	Event          *CollisionDTO  `json:"event,omitempty"`
	Statistics     *StatisticsDTO `json:"statistics,omitempty"`
}

// entityKey : ce qu'on compare pour savoir s'il faut renvoyer une entité.
type entityKey struct {
	lon, lat, rotation, speed float64
	alive, fleeing            bool
	state                     string
}

// Runtime fait tourner une SimulationMA pour l'API : vitesse réelle, états
// (ready, running, paused, finished), paramètres et envoi des changements.
// Chaque pas reste fait par SimulationMA.Step (une goroutine par agent). Le
// Runtime s'assure qu'un seul pas tourne à la fois et que les commandes
// (paramètres, redémarrage) passent entre deux pas.
type Runtime struct {
	mu             sync.RWMutex
	factory        WorldFactory
	cfg            RuntimeConfig
	world          *World
	sim            *SimulationMA
	state          State
	shipSpeedKn    float64 // paramètre ship_speed, gardé quand on fait Restart
	stepsPerSecond float64 // paramètre steps_per_second, gardé quand on fait Restart
	speedCh        chan float64

	updates             chan Message
	last                map[string]entityKey
	revisions           map[string]int64
	sentEvents          int
	runID               string // préfixe des identifiants de collision, nouveau à chaque monde
	lastPublish         time.Time
	lastCetaceanPublish time.Time
}

// NewRuntime crée le premier monde et lance les goroutines des agents, qui
// attendent Start.
func NewRuntime(factory WorldFactory, cfg RuntimeConfig) (*Runtime, error) {
	if factory == nil {
		return nil, fmt.Errorf("la fonction de création du monde est manquante")
	}
	if cfg.StepsPerSecond <= 0 || math.IsNaN(cfg.StepsPerSecond) || math.IsInf(cfg.StepsPerSecond, 0) {
		cfg.StepsPerSecond = 10
	}
	r := &Runtime{
		factory:        factory,
		cfg:            cfg,
		stepsPerSecond: cfg.StepsPerSecond,
		speedCh:        make(chan float64, 1),
		updates:        make(chan Message, 256),
	}
	world, sim, err := r.build()
	if err != nil {
		return nil, err
	}
	r.install(world, sim)
	return r, nil
}

func (r *Runtime) build() (*World, *SimulationMA, error) {
	world, err := r.factory()
	if err != nil {
		return nil, nil, err
	}
	if world == nil || world.Env == nil {
		return nil, nil, fmt.Errorf("la fabrique n'a pas créé de monde")
	}
	sim := NewSimulation(world.Env, world.Agents, world.Objects, Config{MaxStep: r.cfg.MaxStep})
	sim.Start()
	return world, sim, nil
}

// install met en place un monde neuf (à appeler avec le verrou, ou à la construction).
func (r *Runtime) install(world *World, sim *SimulationMA) {
	world.Env.SetGlobalSpeedLimit(r.shipSpeedKn)
	r.world, r.sim, r.state = world, sim, Pret
	r.last = make(map[string]entityKey)
	r.revisions = make(map[string]int64)
	r.sentEvents = 0
	r.lastPublish = time.Time{}
	r.lastCetaceanPublish = time.Time{}
	// Le plugin garde les collisions déjà affichées et ignore un identifiant
	// connu : il faut des identifiants uniques après un Restart ou un
	// redémarrage du serveur.
	r.runID = strconv.FormatInt(time.Now().UnixNano(), 36)
}

// Updates : les messages à envoyer aux clients WebSocket.
func (r *Runtime) Updates() <-chan Message { return r.updates }

// Run fait avancer la simulation à StepsPerSecond tant qu'elle tourne, jusqu'à
// ce que le contexte soit annulé (on arrête alors les agents).
func (r *Runtime) Run(ctx context.Context) {
	r.mu.RLock()
	sps := r.stepsPerSecond
	r.mu.RUnlock()
	ticker := time.NewTicker(stepInterval(sps))
	defer ticker.Stop()
	defer r.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case sps := <-r.speedCh:
			ticker.Reset(stepInterval(sps))
		case <-ticker.C:
			r.advance(ctx)
		}
	}
}

// Close arrête les goroutines des agents du monde courant.
func (r *Runtime) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sim.Close()
}

// advance fait un pas et envoie les changements.
func (r *Runtime) advance(ctx context.Context) {
	r.mu.Lock()
	if r.state != EnCours {
		r.mu.Unlock()
		return
	}
	advanced := r.sim.Step()
	if !advanced || (r.cfg.MaxStep > 0 && r.sim.StepCount() >= r.cfg.MaxStep) {
		r.state = Termine
	}
	now := time.Now()
	forcePublish := r.state != EnCours
	halfStep := stepInterval(r.stepsPerSecond) / 2
	shouldPublish := forcePublish || r.cfg.PublishInterval <= 0 || r.lastPublish.IsZero() || now.Sub(r.lastPublish) >= r.cfg.PublishInterval-halfStep
	includeCetaceanMoves := forcePublish || r.cfg.CetaceanPublishInterval <= 0 || r.lastCetaceanPublish.IsZero() || now.Sub(r.lastCetaceanPublish) >= r.cfg.CetaceanPublishInterval-halfStep

	var delta []EntityDTO
	var collisions []Message
	if advanced {
		if shouldPublish {
			delta = r.changedEntitiesFilteredLocked(includeCetaceanMoves)
		}
		collisions = r.newCollisionsLocked()
	}
	var status *Message
	if shouldPublish {
		r.lastPublish = now
		if includeCetaceanMoves {
			r.lastCetaceanPublish = now
		}
		st := r.statusLocked()
		status = &st
	}
	r.mu.Unlock()

	if len(delta) > 0 {
		r.publish(ctx, Message{Type: "entity_updates", SimulationTime: status.SimulationTime, Entities: delta})
	}
	for _, c := range collisions {
		r.publish(ctx, c)
	}
	if status != nil {
		r.publish(ctx, *status)
	}
}

func (r *Runtime) publish(ctx context.Context, message Message) {
	select {
	case r.updates <- message:
	case <-ctx.Done():
	}
}

// publishNow envoie tout de suite (pour les commandes REST). Si la file est
// pleine, le prochain pas renverra de toute façon l'état actuel.
func (r *Runtime) publishNow(message Message) {
	select {
	case r.updates <- message:
	default:
	}
}

func (r *Runtime) Start() error  { return r.transition(Pret, EnCours, "démarrage") }
func (r *Runtime) Pause() error  { return r.transition(EnCours, EnPause, "pause") }
func (r *Runtime) Resume() error { return r.transition(EnPause, EnCours, "reprise") }

// transition passe de l'état from à l'état to, et prévient les clients.
func (r *Runtime) transition(from, to State, action string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state != from {
		return fmt.Errorf("%s impossible depuis l'état %q", action, r.state)
	}
	r.state = to
	if to == EnPause {
		if delta := r.changedEntitiesFilteredLocked(true); len(delta) > 0 {
			r.publishNow(Message{Type: "entity_updates", SimulationTime: r.world.Env.Time(), Entities: delta})
		}
		now := time.Now()
		r.lastPublish = now
		r.lastCetaceanPublish = now
	}
	r.publishNow(r.statusLocked())
	return nil
}

// Restart recrée un monde neuf (mêmes paramètres, même graine) et arrête les
// agents de l'ancien. On garde le paramètre ship_speed.
func (r *Runtime) Restart() error {
	world, sim, err := r.build() // sans le verrou, le chargement prend quelques secondes
	if err != nil {
		return err
	}
	r.mu.Lock()
	old := r.sim
	r.install(world, sim)
	r.mu.Unlock()
	old.Close()

	r.publishNow(r.Snapshot())
	r.mu.RLock()
	status := r.statusLocked()
	r.mu.RUnlock()
	r.publishNow(status)
	return nil
}

// SetParameter change un paramètre entre deux pas.
//
// ship_speed : vitesse max de tous les navires, partout, en nœuds (0 = pas de
// limite). Ça s'ajoute aux limites des zones, et c'est la plus stricte qui compte.
func (r *Runtime) SetParameter(name string, value any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch name {
	case "ship_speed":
		kn, ok := value.(float64)
		if !ok || math.IsNaN(kn) || math.IsInf(kn, 0) || kn < 0 {
			return fmt.Errorf("ship_speed doit être un nombre positif ou nul (nœuds ; 0 = aucune limite)")
		}
		r.shipSpeedKn = kn
		r.world.Env.SetGlobalSpeedLimit(kn)
		r.publishNow(r.statusLocked())
		return nil
	case "steps_per_second":
		sps, ok := value.(float64)
		if !ok || math.IsNaN(sps) || math.IsInf(sps, 0) || sps < MinStepsPerSecond || sps > MaxStepsPerSecond {
			return fmt.Errorf("steps_per_second doit être compris entre %.0f et %.0f", MinStepsPerSecond, MaxStepsPerSecond)
		}
		r.stepsPerSecond = sps
		select {
		case <-r.speedCh:
		default:
		}
		r.speedCh <- sps
		r.publishNow(r.statusLocked())
		return nil
	default:
		return fmt.Errorf("paramètre non pris en charge : %s", name)
	}
}

// ShipSpeedLimit renvoie le paramètre ship_speed actuel (nœuds, 0 = aucun).
func (r *Runtime) ShipSpeedLimit() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.shipSpeedKn
}

// StepsPerSecond renvoie la cadence cible actuelle (pas par seconde).
func (r *Runtime) StepsPerSecond() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.stepsPerSecond
}

// Status renvoie l'état et le temps simulé (s).
func (r *Runtime) Status() (State, float64) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.state, r.world.Env.Time()
}

// Snapshot : tout l'état (entités et routes), envoyé à chaque connexion.
func (r *Runtime) Snapshot() Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	entities := r.allEntitiesLocked()
	for i := range entities {
		id := entities[i].ID
		if r.revisions[id] == 0 {
			r.revisions[id] = 1
		}
		entities[i].Revision = r.revisions[id]
		if _, ok := r.last[id]; !ok {
			r.last[id] = keyOf(entities[i])
		}
	}
	return Message{
		Type:           "snapshot",
		SimulationTime: r.world.Env.Time(),
		State:          r.state,
		Entities:       entities,
		Routes:         routesToDTO(r.world.Routes),
	}
}

func (r *Runtime) statusLocked() Message {
	st := r.statisticsLocked()
	return Message{Type: "simulation_status", SimulationTime: r.world.Env.Time(), State: r.state, Statistics: &st}
}

func (r *Runtime) statisticsLocked() StatisticsDTO {
	conv := func(s env.SpeciesStats) StatsDTO {
		return StatsDTO{ExpectedEncounters: s.ExpEncounters, ExpectedCollisions: s.ExpCollisions,
			ExpectedDeaths: s.ExpDeaths, Collisions: s.Collisions, Deaths: s.Deaths}
	}
	e := r.world.Env
	out := StatisticsDTO{
		Species:          map[string]StatsDTO{},
		VesselTypes:      map[string]StatsDTO{},
		ShipSpeedLimitKn: r.shipSpeedKn,
		StepsPerSecond:   r.stepsPerSecond,
	}
	var total env.SpeciesStats
	for sp, s := range e.Stats() {
		out.Species[sp] = conv(s)
		total.Add(s)
	}
	for vt, s := range e.StatsByVesselType() {
		out.VesselTypes[vt] = conv(s)
	}
	out.Total = conv(total)
	return out
}

func (r *Runtime) changedEntitiesLocked() []EntityDTO {
	return r.changedEntitiesFilteredLocked(true)
}

func (r *Runtime) changedEntitiesFilteredLocked(includeCetaceanMoves bool) []EntityDTO {
	entities := r.allEntitiesLocked()
	changed := make([]EntityDTO, 0, len(entities))
	for _, entity := range entities {
		k := keyOf(entity)
		prev, ok := r.last[entity.ID]
		if ok && prev == k {
			continue
		}
		if !includeCetaceanMoves && entity.EntityType == "cetacean" && ok && prev.alive == k.alive {
			continue
		}
		r.revisions[entity.ID]++
		entity.Revision = r.revisions[entity.ID]
		r.last[entity.ID] = k
		changed = append(changed, entity)
	}
	return changed
}

// newCollisionsLocked : les messages "collision" pour les collisions tirées
// depuis le dernier envoi.
func (r *Runtime) newCollisionsLocked() []Message {
	events := r.world.Env.Events()
	var out []Message
	for _, ev := range events[r.sentEvents:] {
		r.sentEvents++
		lon, lat := env.ToLonLat(ev.Pos)
		out = append(out, Message{Type: "collision", SimulationTime: ev.Time, Event: &CollisionDTO{
			ID:             fmt.Sprintf("collision_%s_%03d", r.runID, r.sentEvents),
			ShipID:         ShipEntityID(ev.BoatID),
			CetaceanID:     CetaceanEntityID(ev.WhaleID),
			SimulationTime: ev.Time,
			Fatal:          ev.Lethal,
			Coordinates:    Coordinates{Longitude: lon, Latitude: lat},
			Extra: map[string]any{
				"species": ev.Species, "vessel_type": ev.BoatType,
				"speed_kn": ev.SpeedKn, "size_class": ev.Class.String(),
			},
		}})
	}
	return out
}

// ShipEntityID / CetaceanEntityID : identifiants qui ne changent pas, envoyés au plugin.
func ShipEntityID(agentID string) string     { return "ship_" + agentID }
func CetaceanEntityID(agentID string) string { return "cetacean_" + agentID }

func (r *Runtime) allEntitiesLocked() []EntityDTO {
	e := r.world.Env
	boats, whales := e.Boats(), e.Whales()
	entities := make([]EntityDTO, 0, len(boats)+len(whales))
	for _, b := range boats {
		lon, lat := env.ToLonLat(b.Pos)
		entities = append(entities, EntityDTO{
			ID: ShipEntityID(b.ID), EntityType: "ship",
			Coordinates: Coordinates{Longitude: lon, Latitude: lat},
			Rotation:    bearingDegrees(b.Heading),
			Extra: map[string]any{
				"speed": b.Speed, "speed_kn": b.Speed * collision.MsToKnots, "length": b.Length,
				"vessel_type": b.Type, "size_class": b.Class.String(),
			},
		})
	}
	for _, w := range whales {
		lon, lat := env.ToLonLat(w.Pos)
		entities = append(entities, EntityDTO{
			ID: CetaceanEntityID(w.ID), EntityType: "cetacean",
			Coordinates: Coordinates{Longitude: lon, Latitude: lat},
			Rotation:    bearingDegrees(w.Heading),
			Extra: map[string]any{
				"speed": w.Speed, "species": w.Species, "size": w.Length,
				"alive": w.Alive, "state": w.State, "fleeing": w.Responding,
			},
		})
	}
	return entities
}

func keyOf(e EntityDTO) entityKey {
	k := entityKey{lon: e.Coordinates.Longitude, lat: e.Coordinates.Latitude, rotation: e.Rotation}
	k.speed, _ = e.Extra["speed"].(float64)
	k.alive, _ = e.Extra["alive"].(bool)
	k.fleeing, _ = e.Extra["fleeing"].(bool)
	k.state, _ = e.Extra["state"].(string)
	return k
}

func routesToDTO(routes []env.Route) []RouteDTO {
	out := make([]RouteDTO, 0, len(routes))
	for _, rt := range routes {
		item := RouteDTO{ID: rt.Name, Name: rt.Name, VesselType: rt.VesselType}
		for _, p := range rt.Waypoints {
			lon, lat := env.ToLonLat(p)
			item.Waypoints = append(item.Waypoints, Coordinates{Longitude: lon, Latitude: lat})
			item.Coordinates = append(item.Coordinates, [2]float64{lon, lat})
		}
		out = append(out, item)
	}
	return out
}

// bearingDegrees passe d'un angle maths (0 = est, pi/2 = nord) à un cap en
// degrés (0 = nord, 90 = est).
func bearingDegrees(directionRadians float64) float64 {
	degrees := math.Mod(90-directionRadians*180/math.Pi, 360)
	if degrees < 0 {
		degrees += 360
	}
	return degrees
}
