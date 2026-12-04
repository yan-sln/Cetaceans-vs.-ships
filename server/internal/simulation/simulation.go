package simulation

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"server/internal/env"
)

// Config : paramètres d'exécution.
type Config struct {
	MaxStep    int       // nombre de pas (0 ou moins : Step sans limite, et Run ne fait rien)
	PrintEvery int       // print() tous les N pas (0 = seulement à la fin)
	LogWriter  io.Writer // où écrire le journal CSV de log() (nil = pas de journal)
	Out        io.Writer // où écrire print()
}

// SimulationMA : l'environnement, les agents et les objets passifs.
type SimulationMA struct {
	env     *env.Environment
	agts    []Agent
	objects []env.Object

	cfg           Config
	step          int
	printedEvents int
	start         time.Time
	started       bool
	closeOnce     sync.Once
	mu            sync.Mutex // protège step quand on le lit de l'extérieur
}

// NewSimulation met les objets dans l'environnement (pour que les agents
// puissent les voir) et prépare la simulation.
func NewSimulation(e *env.Environment, agts []Agent, objects []env.Object, cfg Config) *SimulationMA {
	e.SetObjects(objects)
	if cfg.Out == nil {
		cfg.Out = io.Discard
	}
	return &SimulationMA{env: e, agts: agts, objects: objects, cfg: cfg}
}

// Run fait toute la simulation : Start, Step jusqu'à MaxStep (rien si
// MaxStep <= 0), le bilan final, puis Close.
func (simu *SimulationMA) Run() {
	simu.Start()
	defer simu.Close()
	for simu.cfg.MaxStep > 0 && simu.Step() {
	}
	if simu.cfg.PrintEvery <= 0 || simu.cfg.MaxStep%simu.cfg.PrintEvery != 0 {
		simu.print() // bilan final, s'il n'a pas déjà été affiché
	}
}

// Start lance une goroutine par agent (elles attendent leur premier Tick) et
// écrit l'en-tête du journal. Ne fait rien si on l'a déjà appelé.
func (simu *SimulationMA) Start() {
	if simu.started {
		return
	}
	simu.started = true
	simu.start = time.Now()
	for _, a := range simu.agts {
		a.Start()
	}
	simu.logHeader()
}

// Step fait un pas de temps : tous les agents perçoivent et décident en
// parallèle, on attend, tous agissent en parallèle, on attend, puis
// l'environnement calcule les collisions. Ensuite log(), et print() tous
// les PrintEvery pas.
//
// Renvoie false sans rien faire quand MaxStep est atteint (pas de limite si
// MaxStep <= 0). Il ne faut pas appeler Step deux fois en même temps.
func (simu *SimulationMA) Step() bool {
	if simu.cfg.MaxStep > 0 && simu.StepCount() >= simu.cfg.MaxStep {
		return false
	}
	simu.Start()
	simu.mu.Lock()
	simu.step++
	step := simu.step
	simu.mu.Unlock()

	simu.phase(step, PhasePercept) // tous perçoivent et décident en parallèle
	simu.phase(step, PhaseAct)     // tous agissent en parallèle
	simu.env.Resolve()             // l'environnement calcule les collisions

	simu.log()
	if simu.cfg.PrintEvery > 0 && step%simu.cfg.PrintEvery == 0 {
		simu.print()
	}
	return true
}

// Close arrête les goroutines des agents (en fermant leurs canaux). Après,
// la simulation ne peut plus avancer.
func (simu *SimulationMA) Close() {
	simu.closeOnce.Do(func() {
		if !simu.started {
			return
		}
		for _, a := range simu.agts {
			close(a.SyncChan())
		}
	})
}

// phase envoie un Tick à chaque agent et attend qu'ils aient tous fini.
func (simu *SimulationMA) phase(step int, p Phase) {
	var wg sync.WaitGroup
	wg.Add(len(simu.agts))
	for _, a := range simu.agts {
		a.SyncChan() <- Tick{Step: step, Phase: p, done: &wg}
	}
	wg.Wait()
}

// StepCount renvoie le nombre de pas déjà faits (on peut l'appeler pendant que ça tourne).
func (simu *SimulationMA) StepCount() int {
	simu.mu.Lock()
	defer simu.mu.Unlock()
	return simu.step
}

// log écrit une ligne CSV par pas : les cumuls par espèce puis par type de navire.
func (simu *SimulationMA) log() {
	w := simu.cfg.LogWriter
	if w == nil {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d,%.0f", simu.env.Step(), simu.env.Time())
	writeStats := func(stats map[string]env.SpeciesStats, keys []string) {
		for _, k := range keys {
			s := stats[k]
			fmt.Fprintf(&b, ",%.6g,%.6g,%.6g,%.6g,%d,%d", s.ExpCollisions, s.ExpDeaths, s.ExpDeathsLow, s.ExpDeathsHigh, s.Collisions, s.Deaths)
		}
	}
	writeStats(simu.env.Stats(), simu.env.SpeciesNames())
	writeStats(simu.env.StatsByVesselType(), simu.env.VesselTypes())
	noise := simu.env.NoiseStatsBySpecies()
	for _, sp := range simu.env.SpeciesNames() {
		n := noise[sp]
		fmt.Fprintf(&b, ",%.6g,%.6g,%d", n.Exposed120/3600, n.Fleeing/3600, n.Responses)
	}
	b.WriteByte('\n')
	io.WriteString(w, b.String())
}

func (simu *SimulationMA) logHeader() {
	w := simu.cfg.LogWriter
	if w == nil {
		return
	}
	cols := []string{"step", "time_s"}
	statCols := func(p string) {
		cols = append(cols, p+"_exp_coll", p+"_exp_morts", p+"_exp_morts_basse", p+"_exp_morts_haute", p+"_coll", p+"_morts")
	}
	for _, sp := range simu.env.SpeciesNames() {
		statCols(sp)
	}
	for _, vt := range simu.env.VesselTypes() {
		statCols("navire_" + vt)
	}
	for _, sp := range simu.env.SpeciesNames() {
		cols = append(cols, sp+"_h_sup120dB", sp+"_h_fuite", sp+"_fuites")
	}
	io.WriteString(w, strings.Join(cols, ",")+"\n")
}

// print affiche un résumé de l'état actuel.
func (simu *SimulationMA) print() {
	out := simu.cfg.Out
	t := simu.env.Time()
	fmt.Fprintf(out, "\n=== pas %d — t = %.1f h simulées (%.1f s réelles, %d agents) ===\n",
		simu.env.Step(), t/3600, time.Since(simu.start).Seconds(), len(simu.agts))

	// Morts attendues avec l'hypothèse de létalité choisie, et la fourchette basse
	// - haute (qui ne change que pour les espèces hors du GLM).
	fmt.Fprintf(out, "%-14s %12s %12s %12s %19s %8s %6s\n", "espèce", "E[renc.]", "E[coll.]", "E[morts]", "fourchette E[morts]", "coll.", "morts")
	stats := simu.env.Stats()
	var tot env.SpeciesStats
	for _, sp := range simu.env.SpeciesNames() {
		s := stats[sp]
		fmt.Fprintf(out, "%-14s %12.4g %12.4g %12.4g %19s %8d %6d\n", sp, s.ExpEncounters, s.ExpCollisions, s.ExpDeaths,
			fourchette(s), s.Collisions, s.Deaths)
		tot.Add(s)
	}
	fmt.Fprintf(out, "%-14s %12.4g %12.4g %12.4g %19s %8d %6d\n", "TOTAL", tot.ExpEncounters, tot.ExpCollisions, tot.ExpDeaths,
		fourchette(tot), tot.Collisions, tot.Deaths)

	// Par type de navire : flotte, distance, temps ralenti et part du risque
	type agg struct {
		n          int
		dist, slow float64
		classes    map[string]int
	}
	parType := map[string]*agg{}
	for _, b := range simu.env.Boats() {
		a := parType[b.Type]
		if a == nil {
			a = &agg{classes: map[string]int{}}
			parType[b.Type] = a
		}
		a.n++
		a.dist += b.Distance
		a.slow += b.SlowTime
		a.classes[b.Class.String()]++
	}
	byType := simu.env.StatsByVesselType()
	fmt.Fprintf(out, "%-10s %5s %-16s %11s %11s %12s %12s %19s %6s %6s\n",
		"navires", "nb", "classes", "dist. (km)", "ralenti (h)", "E[coll.]", "E[morts]", "fourchette E[morts]", "coll.", "morts")
	for _, vt := range simu.env.VesselTypes() {
		a, s := parType[vt], byType[vt]
		cl := ""
		for _, c := range []string{"S", "M", "L", "XL"} {
			if a.classes[c] > 0 {
				cl += fmt.Sprintf("%s:%d ", c, a.classes[c])
			}
		}
		fmt.Fprintf(out, "%-10s %5d %-16s %11.0f %11.1f %12.4g %12.4g %19s %6d %6d\n",
			vt, a.n, cl, a.dist/1000, a.slow/3600, s.ExpCollisions, s.ExpDeaths, fourchette(s), s.Collisions, s.Deaths)
	}
	// Bruit : exposition (individus x heures) et fuites, par espèce
	noise := simu.env.NoiseStatsBySpecies()
	fmt.Fprintf(out, "%-14s %14s %14s %12s %8s\n", "bruit", "h ≥ 120 dB", "h ≥ 140 dB", "h en fuite", "fuites")
	for _, sp := range simu.env.SpeciesNames() {
		n := noise[sp]
		fmt.Fprintf(out, "%-14s %14.1f %14.1f %12.1f %8d\n", sp, n.Exposed120/3600, n.Exposed140/3600, n.Fleeing/3600, n.Responses)
	}
	evs := simu.env.Events()
	newEvs := evs[simu.printedEvents:]
	simu.printedEvents = len(evs)
	for _, ev := range newEvs { // seulement les collisions depuis le dernier affichage
		fmt.Fprintf(out, "  ★ pas %d : %s [%s] × %s (%s, %.0f nœuds) létale=%v\n",
			ev.Step, ev.BoatID, ev.BoatType, ev.WhaleID, ev.Species, ev.SpeedKn, ev.Lethal)
	}
}

// fourchette affiche les morts attendues en hypothèse basse et haute, ou "="
// quand c'est pareil (espèces couvertes par le GLM).
func fourchette(s env.SpeciesStats) string {
	if s.ExpDeathsHigh-s.ExpDeathsLow <= 1e-9*(1+s.ExpDeathsLow) {
		return "="
	}
	return fmt.Sprintf("%.3g – %.3g", s.ExpDeathsLow, s.ExpDeathsHigh)
}
