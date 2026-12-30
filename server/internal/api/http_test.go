package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

func TestHealthIncludesShipSpeedLimit(t *testing.T) {
	factory := func() (*simulation.World, error) {
		g := env.NewGrid(env.LonLat(-16.9, 28.0), 1000, 10, 10, 1000)
		e := env.New(g, collision.CanarySpecies(), 60, 1)
		return &simulation.World{Env: e}, nil
	}
	r, err := simulation.NewRuntime(factory, simulation.RuntimeConfig{StepsPerSecond: 10})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	go func() {
		for range r.Updates() {
		}
	}()

	srv := NewServer(r)
	check := func(want float64) {
		t.Helper()
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status HTTP %d, attendu 200", rec.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		val, ok := body["ship_speed_limit_kn"]
		if !ok {
			t.Fatalf("champ ship_speed_limit_kn absent de /health : %v", body)
		}
		if got, ok := val.(float64); !ok || got != want {
			t.Fatalf("ship_speed_limit_kn = %v, attendu %v", val, want)
		}
	}

	check(0)
	if err := r.SetParameter("ship_speed", 12.0); err != nil {
		t.Fatal(err)
	}
	check(12)
}
