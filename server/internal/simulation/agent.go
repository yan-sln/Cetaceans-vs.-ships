// Package simulation fait tourner la simulation multi-agents : chaque agent a
// sa propre goroutine et la simulation les fait avancer pas par pas.
package simulation

import (
	"sync"

	"server/internal/env"
)

// Agent : ce que doivent avoir les navires et les cétacés.
//
// À chaque pas de temps (c'est Simulation qui gère) :
//
//  1. Percept(env) puis Deliberate() : tous les agents en même temps, on ne
//     fait que lire l'environnement
//     (on attend que tout le monde ait fini)
//  2. Act(env) : tous en même temps, chacun ne modifie que son propre corps
//     (on attend encore)
//  3. env.Resolve() : l'environnement calcule les collisions, tout seul
type Agent interface {
	ID() string
	Start()                     // lance la goroutine de l'agent
	Percept(e *env.Environment) // lit l'environnement et remplit la perception de l'agent
	Deliberate()                // décide, sans toucher à l'environnement
	Act(e *env.Environment)     // applique la décision dans l'environnement
	SyncChan() chan Tick        // canal par lequel la simulation donne le départ
}

// Phase d'un pas de temps.
type Phase int

const (
	PhasePercept Phase = iota // Percept + Deliberate
	PhaseAct                  // Act
)

// Tick : message envoyé à un agent pour qu'il fasse une phase. Quand il a
// fini, il le dit avec le WaitGroup.
type Tick struct {
	Step  int
	Phase Phase
	done  *sync.WaitGroup
}

// BaseAgent regroupe ce qui est commun à tous les agents : identifiant,
// environnement, canal de synchro et boucle principale. On l'embarque dans
// chaque agent.
type BaseAgent struct {
	id   string
	Env  *env.Environment
	sync chan Tick
}

func NewBaseAgent(id string, e *env.Environment) BaseAgent {
	return BaseAgent{id: id, Env: e, sync: make(chan Tick, 1)}
}

func (b *BaseAgent) ID() string          { return b.id }
func (b *BaseAgent) SyncChan() chan Tick { return b.sync }

// Run lance la goroutine de l'agent. Elle attend les Ticks, fait la phase
// demandée et prévient la simulation, jusqu'à ce que le canal soit fermé.
// self est l'agent concret : comme Go n'a pas de méthodes virtuelles, chaque
// agent appelle b.Run(self) dans son Start.
func (b *BaseAgent) Run(self Agent) {
	go func() {
		for t := range b.sync {
			switch t.Phase {
			case PhasePercept:
				self.Percept(b.Env)
				self.Deliberate()
			case PhaseAct:
				self.Act(b.Env)
			}
			t.done.Done()
		}
	}()
}
