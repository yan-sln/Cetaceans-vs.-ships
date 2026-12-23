package simulation

import (
	"context"
	"testing"
	"time"

	"server/internal/collision"
	"server/internal/env"
)

// testShip : navire tout simple qui fait des allers-retours est-ouest à sa
// vitesse de croisière, limitée par la limite de vitesse qu'il voit.
type testShip struct {
	BaseAgent
	cruiseKn          float64
	minX, maxX        float64 // aller-retour entre ces abscisses (UTM)
	pos               env.Vec2
	limitKn           float64
	hasLimit          bool
	dt                float64
	nextPos           env.Vec2
	nextSpeed, nextHd float64
}

func (s *testShip) Start() { s.Run(s) }
func (s *testShip) Percept(e *env.Environment) {
	b, _ := e.Boat(s.ID())
	s.pos, s.dt = b.Pos, e.Dt
	s.limitKn, s.hasLimit = e.SpeedLimitAt(b.Pos, b.Type)
}
func (s *testShip) Deliberate() {
	kn := s.cruiseKn
	if s.hasLimit && s.limitKn < kn {
		kn = s.limitKn
	}
	v := kn / collision.MsToKnots
	x := s.pos.X + v*s.dt
	if x > s.maxX {
		x = s.minX
	}
	s.nextPos, s.nextSpeed = env.Vec2{X: x, Y: s.pos.Y}, v
}
func (s *testShip) Act(e *env.Environment) {
	e.UpdateBoat(s.ID(), s.nextPos, s.nextHd, s.nextSpeed, s.cruiseKn/collision.MsToKnots)
}

func testWorld() (*World, error) {
	g := env.NewGrid(env.LonLat(-16.9, 28.0), 1000, 20, 10, 1500)
	e := env.New(g, collision.CanarySpecies(), 60, 1)
	o := g.Origin
	var agts []Agent
	for i, kn := range []float64{25, 14} {
		id := []string{"ferry_01", "cargo_01"}[i]
		s := &testShip{BaseAgent: NewBaseAgent(id, e), cruiseKn: kn, minX: o.X + 1000, maxX: o.X + 19000}
		e.AddBoat(env.BoatBody{ID: id, Type: env.TypeCargo, Length: 120,
			Class: collision.ClassFromLength(120), Pos: o.Add(env.Vec2{X: 1000, Y: 3000 + 2000*float64(i)})})
		agts = append(agts, s)
	}
	route := env.Route{Name: "ligne", VesselType: env.TypeCargo, Waypoints: []env.Vec2{o.Add(env.Vec2{X: 500, Y: 5000}), o.Add(env.Vec2{X: 19500, Y: 5000})}}
	return &World{Env: e, Agents: agts, Routes: []env.Route{route}}, nil
}

func newTestRuntime(t *testing.T, maxStep int) *Runtime {
	t.Helper()
	r, err := NewRuntime(testWorld, RuntimeConfig{MaxStep: maxStep, StepsPerSecond: 1000})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	go func() { // vide la file d'envoi, comme le ferait le Hub
		for range r.Updates() {
		}
	}()
	return r
}

func TestRuntimeStatesAndFinish(t *testing.T) {
	r := newTestRuntime(t, 5)
	ctx := context.Background()
	if err := r.Pause(); err == nil {
		t.Fatal("pause impossible avant le démarrage")
	}
	r.advance(ctx) // prêt : aucun pas
	if _, tm := r.Status(); tm != 0 {
		t.Fatalf("aucun pas ne doit tourner avant Start (t = %v)", tm)
	}
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	r.advance(ctx)
	if err := r.Pause(); err != nil {
		t.Fatal(err)
	}
	r.advance(ctx) // en pause : aucun pas
	if _, tm := r.Status(); tm != 60 {
		t.Fatalf("un seul pas attendu (t = %v)", tm)
	}
	if err := r.Resume(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		r.advance(ctx)
	}
	if st, tm := r.Status(); st != Termine || tm != 300 {
		t.Fatalf("après MaxStep : état %q, t = %v (attendu finished, 300 s)", st, tm)
	}
	if err := r.Restart(); err != nil {
		t.Fatal(err)
	}
	if st, tm := r.Status(); st != Pret || tm != 0 {
		t.Fatalf("après Restart : état %q, t = %v", st, tm)
	}
}

func TestShipSpeedLimitsAllShips(t *testing.T) {
	r := newTestRuntime(t, 0)
	ctx := context.Background()
	if err := r.SetParameter("ship_speed", -1.0); err == nil {
		t.Fatal("valeur négative acceptée")
	}
	if err := r.SetParameter("ship_speed", "vite"); err == nil {
		t.Fatal("valeur non numérique acceptée")
	}
	if err := r.SetParameter("inconnu", 1.0); err == nil {
		t.Fatal("paramètre inconnu accepté")
	}
	if err := r.SetParameter("ship_speed", 10.0); err != nil {
		t.Fatal(err)
	}
	r.Start()
	for i := 0; i < 3; i++ {
		r.advance(ctx)
	}
	for _, e := range r.Snapshot().Entities {
		if kn := e.Extra["speed_kn"].(float64); kn > 10+1e-9 {
			t.Fatalf("%s à %.1f nœuds malgré ship_speed = 10", e.ID, kn)
		}
	}
	// Gardé au redémarrage ; 0 enlève la limite.
	if err := r.Restart(); err != nil {
		t.Fatal(err)
	}
	if r.ShipSpeedLimit() != 10 {
		t.Fatal("ship_speed doit être conservé au redémarrage")
	}
	r.SetParameter("ship_speed", 0.0)
	r.Start()
	r.advance(ctx)
	fast := false
	for _, e := range r.Snapshot().Entities {
		fast = fast || e.Extra["speed_kn"].(float64) > 20
	}
	if !fast {
		t.Fatal("ship_speed = 0 doit lever la limite (le ferry de 25 nœuds devrait la dépasser)")
	}
}

func TestSnapshotGeographicAndRevisions(t *testing.T) {
	r := newTestRuntime(t, 0)
	snap := r.Snapshot()
	if len(snap.Entities) != 2 || snap.Entities[0].EntityType != "ship" || snap.Entities[0].ID != "ship_cargo_01" {
		t.Fatalf("entités inattendues : %+v", snap.Entities)
	}
	c := snap.Entities[0].Coordinates
	if c.Longitude > -16.6 || c.Longitude < -17 || c.Latitude < 27.9 || c.Latitude > 28.2 {
		t.Fatalf("coordonnées hors des Canaries : %+v", c)
	}
	if len(snap.Routes) != 1 || len(snap.Routes[0].Coordinates) != 2 || snap.Routes[0].Name != "ligne" {
		t.Fatalf("routes inattendues : %+v", snap.Routes)
	}
	r.Start()
	r.mu.Lock()
	r.sim.Step()
	delta := r.changedEntitiesLocked()
	r.mu.Unlock()
	if len(delta) != 2 || delta[0].Revision != 2 {
		t.Fatalf("les navires en mouvement doivent passer en révision 2 : %+v", delta)
	}
	if b := bearingDegrees(0); b != 90 {
		t.Fatalf("cap est = 90°, obtenu %v", b)
	}
}

func TestPublishThrottleAndCetaceanFilter(t *testing.T) {
	r, err := NewRuntime(testWorld, RuntimeConfig{MaxStep: 5, StepsPerSecond: 1000, PublishInterval: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	drain := func() (out []Message) {
		for {
			select {
			case m := <-r.Updates():
				out = append(out, m)
			default:
				return out
			}
		}
	}

	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	drain()
	r.advance(context.Background()) // 1er pas : publié
	if got := drain(); len(got) != 2 || got[0].Type != "entity_updates" {
		t.Fatalf("1er pas non publié : %+v", got)
	}
	r.advance(context.Background()) // 2e pas : bridé par PublishInterval
	if got := drain(); len(got) != 0 {
		t.Fatalf("2e pas devait être bridé : %+v", got)
	}
	if err := r.Pause(); err != nil {
		t.Fatal(err)
	}
	if got := drain(); len(got) != 2 || got[0].Type != "entity_updates" || got[1].State != EnPause {
		t.Fatalf("Pause devait flusher deltas + statut : %+v", got)
	}

	r.mu.Lock()
	o := r.world.Env.Grid().Origin
	r.world.Env.AddWhale(env.WhaleBody{ID: "w1", Species: "cachalot", Pos: o, Speed: 1, State: "foraging", Alive: true})
	r.mu.Unlock()
	_ = r.Snapshot()

	r.mu.Lock()
	// Déplacement + changement de state : différé tant que alive ne change pas.
	r.world.Env.UpdateWhale("w1", o.Add(env.Vec2{X: 50, Y: 0}), 0, 1, "resting")
	moved := r.changedEntitiesFilteredLocked(false)
	// Changement d'état critique (alive) : bypass immédiat.
	prev := r.last["cetacean_w1"]
	prev.alive = false
	r.last["cetacean_w1"] = prev
	changed := r.changedEntitiesFilteredLocked(false)
	r.mu.Unlock()
	if len(moved) != 0 || len(changed) != 1 || changed[0].ID != "cetacean_w1" {
		t.Fatalf("filtre cétacé invalide : moved=%+v changed=%+v", moved, changed)
	}
}

func TestStepsPerSecondParameter(t *testing.T) {
	r := newTestRuntime(t, 0)
	for _, bad := range []any{0.0, -5.0, 999.0, "vite"} {
		if err := r.SetParameter("steps_per_second", bad); err == nil {
			t.Fatalf("valeur invalide acceptée : %v", bad)
		}
	}
	if err := r.SetParameter("steps_per_second", 50.0); err != nil {
		t.Fatal(err)
	}
	if err := r.Restart(); err != nil {
		t.Fatal(err)
	}
	if got := r.StepsPerSecond(); got != 50.0 {
		t.Fatalf("steps_per_second doit être conservé au Restart : obtenu %v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Run(ctx)
	}()
	if err := r.SetParameter("steps_per_second", 100.0); err != nil {
		cancel()
		<-done
		t.Fatal(err)
	}
	cancel()
	<-done
	if got := r.StepsPerSecond(); got != 100.0 {
		t.Fatalf("attendu 100 pas/s, obtenu %v", got)
	}
}
