package simulation

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"time"

	"server/internal/environment"
)

// Ces coordonnées sont une origine provisoire pour visualiser le monde local
// de démonstration près des Canaries. Elles devront être remplacées par une
// vraie transformation depuis le CRS projeté retenu pour le projet.
const (
	originLongitude = -15.5
	originLatitude  = 28.1
	earthRadiusM    = 6378137.0
)

type Coordinates struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

type EntityDTO struct {
	ID          string         `json:"id"`
	EntityType  string         `json:"entity_type"`
	Revision    int64          `json:"revision"`
	Coordinates Coordinates    `json:"coordinates"`
	Rotation    float64        `json:"rotation"`
	Extra       map[string]any `json:"extra"`
}

type RouteDTO struct {
	ID        string        `json:"id"`
	Waypoints []Coordinates `json:"waypoints"`
}

type Message struct {
	Type           string      `json:"type"`
	SimulationTime float64     `json:"simulation_time,omitempty"`
	State          State       `json:"state,omitempty"`
	Entities       []EntityDTO `json:"entities,omitempty"`
	Routes         []RouteDTO  `json:"routes,omitempty"`
}

type Runtime struct {
	mu              sync.RWMutex
	engine          *Engine
	config          Config
	worldFactory    func() *environment.World
	updates         chan Message
	lastFingerprint map[string]string
	revisions       map[string]int64
}

func NewRuntime(worldFactory func() *environment.World, config Config) (*Runtime, error) {
	if worldFactory == nil {
		return nil, fmt.Errorf("la fonction de création du monde est manquante")
	}
	world := worldFactory()
	engine, err := NewEngine(world, config)
	if err != nil {
		return nil, err
	}

	return &Runtime{
		engine:          engine,
		config:          config,
		worldFactory:    worldFactory,
		updates:         make(chan Message, 256),
		lastFingerprint: make(map[string]string),
		revisions:       make(map[string]int64),
	}, nil
}

func (r *Runtime) Updates() <-chan Message { return r.updates }

// Run fait avancer le moteur à la cadence réelle correspondant au pas de
// simulation. Le moteur reste arrêté tant qu'une commande Start n'est reçue.
func (r *Runtime) Run(ctx context.Context) {
	interval := time.Duration(r.config.PasTemps * float64(time.Second))
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.advance(ctx)
		}
	}
}

func (r *Runtime) advance(ctx context.Context) {
	r.mu.Lock()
	if r.engine.Etat != EnCours {
		r.mu.Unlock()
		return
	}

	advanced := r.engine.Step()
	state := r.engine.Etat
	simTime := r.engine.Horloge.TempsEcoule
	var delta []EntityDTO
	if advanced {
		delta = r.changedEntitiesLocked()
	}
	r.mu.Unlock()

	if len(delta) > 0 {
		r.publish(ctx, Message{
			Type:           "entity_updates",
			SimulationTime: simTime,
			Entities:       delta,
		})
	}

	r.publish(ctx, Message{
		Type:           "simulation_status",
		SimulationTime: simTime,
		State:          state,
	})
}

func (r *Runtime) publish(ctx context.Context, message Message) {
	select {
	case r.updates <- message:
	case <-ctx.Done():
	}
}

func (r *Runtime) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engine.Etat != Pret {
		return fmt.Errorf("démarrage impossible depuis l'état %q", r.engine.Etat)
	}
	r.engine.Start()
	r.publishStatusLocked()
	return nil
}

func (r *Runtime) Pause() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engine.Etat != EnCours {
		return fmt.Errorf("pause impossible depuis l'état %q", r.engine.Etat)
	}
	r.engine.Pause()
	r.publishStatusLocked()
	return nil
}

func (r *Runtime) Resume() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engine.Etat != EnPause {
		return fmt.Errorf("reprise impossible depuis l'état %q", r.engine.Etat)
	}
	r.engine.Resume()
	r.publishStatusLocked()
	return nil
}

func (r *Runtime) Restart() error {
	world := r.worldFactory()
	engine, err := NewEngine(world, r.config)
	if err != nil {
		return err
	}

	r.mu.Lock()
	r.engine = engine
	r.lastFingerprint = make(map[string]string)
	r.revisions = make(map[string]int64)
	r.mu.Unlock()

	snapshot := r.Snapshot()
	r.publishNow(snapshot)
	r.publishNow(Message{Type: "simulation_status", SimulationTime: 0, State: Pret})
	return nil
}

func (r *Runtime) SetParameter(name string, value any) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	switch name {
	case "ship_speed":
		speed, ok := value.(float64)
		if !ok || math.IsNaN(speed) || math.IsInf(speed, 0) || speed < 0 {
			return fmt.Errorf("ship_speed doit être un nombre positif ou nul")
		}
		for i := range r.engine.Monde.Ships {
			r.engine.Monde.Ships[i].Speed = speed
		}
		changed := r.changedEntitiesLocked()
		if len(changed) > 0 {
			r.publishNow(Message{Type: "entity_updates", SimulationTime: r.engine.Horloge.TempsEcoule, Entities: changed})
		}
		return nil
	default:
		return fmt.Errorf("paramètre non pris en charge : %s", name)
	}
}

func (r *Runtime) Status() (State, float64) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.engine.Etat, r.engine.Horloge.TempsEcoule
}

func (r *Runtime) Snapshot() Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	entities := r.allEntitiesLocked()
	for i := range entities {
		id := entities[i].ID
		fingerprint := entityFingerprint(entities[i])
		if r.revisions[id] == 0 {
			r.revisions[id] = 1
		}
		entities[i].Revision = r.revisions[id]
		r.lastFingerprint[id] = fingerprint
	}
	return Message{
		Type:           "snapshot",
		SimulationTime: r.engine.Horloge.TempsEcoule,
		State:          r.engine.Etat,
		Entities:       entities,
		Routes:         routesToDTO(r.engine.Monde),
	}
}

func (r *Runtime) changedEntitiesLocked() []EntityDTO {
	entities := r.allEntitiesLocked()
	changed := make([]EntityDTO, 0, len(entities))
	for _, entity := range entities {
		id := entity.ID
		fingerprint := entityFingerprint(entity)
		if previous, exists := r.lastFingerprint[id]; !exists || previous != fingerprint {
			r.revisions[id]++
			entity.Revision = r.revisions[id]
			r.lastFingerprint[id] = fingerprint
			changed = append(changed, entity)
		}
	}
	return changed
}

func entityFingerprint(entity EntityDTO) string {
	entity.Revision = 0
	encoded, _ := json.Marshal(entity)
	return string(encoded)
}

func (r *Runtime) allEntitiesLocked() []EntityDTO {
	world := r.engine.Monde
	entities := make([]EntityDTO, 0, len(world.Ships)+len(world.Cetaceans))

	for _, ship := range world.Ships {
		id := fmt.Sprintf("ship_%03d", ship.ID)
		entities = append(entities, EntityDTO{
			ID: id, EntityType: "ship",
			Coordinates: localToGeographic(ship.Position.X, ship.Position.Y),
			Rotation:    bearingDegrees(ship.Direction),
			Extra: map[string]any{
				"speed": ship.Speed, "length": ship.Length,
				"width": ship.Width, "draft": ship.Draft,
			},
		})
	}

	for _, cetacean := range world.Cetaceans {
		id := fmt.Sprintf("cetacean_%03d", cetacean.ID)
		entities = append(entities, EntityDTO{
			ID: id, EntityType: "cetacean",
			Coordinates: localToGeographic(cetacean.Position.X, cetacean.Position.Y),
			Rotation:    bearingDegrees(cetacean.Direction),
			Extra: map[string]any{
				"speed": cetacean.Speed, "depth": cetacean.Depth,
				"species": cetacean.Species, "alive": cetacean.Alive,
			},
		})
	}
	return entities
}

func routesToDTO(world *environment.World) []RouteDTO {
	routes := make([]RouteDTO, 0, len(world.Routes))
	for _, route := range world.Routes {
		item := RouteDTO{ID: fmt.Sprintf("route_%03d", route.ID)}
		for _, point := range route.Waypoints {
			item.Waypoints = append(item.Waypoints, localToGeographic(point.X, point.Y))
		}
		routes = append(routes, item)
	}
	return routes
}

// Conversion locale équirectangulaire provisoire : X vers l'est, Y vers le nord.
func localToGeographic(xMeters, yMeters float64) Coordinates {
	latitude := originLatitude + (yMeters/earthRadiusM)*(180/math.Pi)
	longitude := originLongitude + (xMeters/(earthRadiusM*math.Cos(originLatitude*math.Pi/180)))*(180/math.Pi)
	return Coordinates{Longitude: longitude, Latitude: latitude}
}

// Le moteur stocke un angle mathématique : 0=Est, pi/2=Nord.
// La sortie est un azimut en degrés : 0=Nord, 90=Est.
func bearingDegrees(directionRadians float64) float64 {
	degrees := 90 - directionRadians*180/math.Pi
	degrees = math.Mod(degrees, 360)
	if degrees < 0 {
		degrees += 360
	}
	return degrees
}

func (r *Runtime) publishStatusLocked() {
	message := Message{
		Type:           "simulation_status",
		SimulationTime: r.engine.Horloge.TempsEcoule,
		State:          r.engine.Etat,
	}
	select {
	case r.updates <- message:
	default:
		// Les réponses HTTP restent prioritaires. Le prochain tick republiera
		// l'état courant si la file de diffusion est momentanément saturée.
	}
}

func (r *Runtime) publishNow(message Message) {
	select {
	case r.updates <- message:
	default:
	}
}
