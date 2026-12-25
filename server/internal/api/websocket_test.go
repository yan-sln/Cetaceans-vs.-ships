package api

import (
	"testing"

	"server/internal/simulation"
)

func TestWSClientCoalescing(t *testing.T) {
	c := newWSClient(nil)

	// Ancien delta et collision qui doivent être écrasés par un nouveau snapshot.
	c.enqueue(simulation.Message{Type: "entity_updates", Entities: []simulation.EntityDTO{{ID: "old", Revision: 1}}})
	c.enqueue(simulation.Message{Type: "collision", Event: &simulation.CollisionDTO{ID: "col_old"}})
	c.enqueue(simulation.Message{Type: "snapshot", SimulationTime: 0})

	// Deltas, status multiples et collision fiable après snapshot.
	c.enqueue(simulation.Message{Type: "entity_updates", SimulationTime: 60, Entities: []simulation.EntityDTO{{ID: "ship_1", Revision: 1}, {ID: "whale_1", Revision: 1}}})
	c.enqueue(simulation.Message{Type: "entity_updates", SimulationTime: 120, Entities: []simulation.EntityDTO{{ID: "ship_1", Revision: 2}}})
	c.enqueue(simulation.Message{Type: "simulation_status", SimulationTime: 60, State: simulation.EnCours})
	c.enqueue(simulation.Message{Type: "simulation_status", SimulationTime: 120, State: simulation.EnPause})
	c.enqueue(simulation.Message{Type: "collision", SimulationTime: 120, Event: &simulation.CollisionDTO{ID: "col_new"}})

	var got []simulation.Message
	for {
		msg, ok := c.popNext()
		if !ok {
			break
		}
		got = append(got, msg)
	}
	if len(got) != 4 || got[0].Type != "snapshot" || got[1].Type != "collision" || got[2].Type != "entity_updates" || got[3].Type != "simulation_status" {
		t.Fatalf("ordre/nombre inattendus : %+v", got)
	}
	if got[1].Event.ID != "col_new" || got[3].State != simulation.EnPause || len(got[2].Entities) != 2 {
		t.Fatalf("coalescing invalide : %+v", got)
	}
	for _, e := range got[2].Entities {
		if e.ID == "ship_1" && e.Revision != 2 {
			t.Fatalf("ship_1 doit garder rev 2, obtenu %d", e.Revision)
		}
	}

	// Alternance entités / statut pour éviter la famine d'un client lent.
	c.enqueue(simulation.Message{Type: "entity_updates", Entities: []simulation.EntityDTO{{ID: "ship_1", Revision: 3}}})
	c.enqueue(simulation.Message{Type: "simulation_status", State: simulation.EnCours})
	m1, _ := c.popNext()
	c.enqueue(simulation.Message{Type: "entity_updates", Entities: []simulation.EntityDTO{{ID: "ship_1", Revision: 4}}})
	m2, _ := c.popNext()
	if m1.Type != "entity_updates" || m2.Type != "simulation_status" {
		t.Fatalf("alternance attendue entity_updates puis simulation_status, obtenu %q puis %q", m1.Type, m2.Type)
	}
}
