// Package scenario construit la simulation des Canaries à partir des données
// de data/ : l'environnement, les objets passifs (routes, ports, zones) et
// les agents (navires et cétacés). Il sert au serveur (cmd/simulation) et au
// calcul en lot (cmd/batch).
//
// Ce qu'on charge :
//
//   - la bathymétrie EMODnet 2022 sur une grille de 1 km en UTM 28N ;
//   - les routes par type de navire, tirées des densités AIS EMODnet/EMSA
//     2022-2025. Chaque type (cargo, pétrolier, passager, pêche, autre) est un
//     agent à part qui ne prend que ses routes. Les débits viennent des
//     horaires pour les ferries, et d'un ajustement sur les cartes pour le
//     reste. Le nombre de navires est déduit du trafic annuel (loi de Little),
//     avec en plus le facteur de complétion du type (Completer) ;
//   - des navires sans AIS : les bateaux d'observation (41 licences dans le
//     sud-ouest de Tenerife) et des petits bateaux (Petits) ;
//   - les cétacés, avec des effectifs calés sur les estimations publiées et un
//     habitat qui dépend de la profondeur, de l'île et de la côte (habitat.go) ;
//   - les zones réglementées : zones à éviter de l'OMI (interdites aux
//     pétroliers en transit), réserves marines (10 nœuds dans la réserve
//     intégrale de La Palma, pas de pêche dans les réserves intégrales) et la
//     zone maritime particulièrement vulnérable (scénario LimiteZMPV).
//
// Ce qui reste des hypothèses : les caractéristiques des navires
// (agents.Profiles) et les facteurs [H] de habitat.go.
package scenario

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"server/internal/agents"
	"server/internal/collision"
	"server/internal/env"
	"server/internal/simulation"
)

// Params : paramètres du scénario. Les chemins partent du dossier où on lance
// le programme (server/).
type Params struct {
	Variantes            bool // trois détours pour les ferries
	Bathy, Routes, Zones string

	Dt          float64 // pas de temps (s)
	Seed        int64
	Trafic      float64 // multiplie la taille des flottes
	Completer   bool    // appliquer ou non le facteur de complétion de chaque type
	Petits      float64 // facteur pour les petits navires sans AIS (1 = rien en plus)
	NObs        int     // bateaux d'observation avec licence
	NObsIllegal int     // bateaux d'observation sans licence
	Mois        int     // mois de 1 à 12 (le rorqual de Bryde dépend de la saison)
	Cetaces     float64 // multiplie les effectifs de cétacés
	Letalite    string  // "basse" ou "haute" : létalité du globicéphale et du Cuvier
	Bruit       bool    // si vrai, les cétacés fuient le bruit des navires
	LimiteZMPV  float64 // nœuds dans la zone maritime particulièrement vulnérable (0 = pas de limite)

	NoiseMap      bool   // calculer la carte du bruit moyen
	ExportHabitat string // dossier où écrire la densité de chaque espèce (vide = on n'écrit rien)

	Out io.Writer // messages pendant la construction (nil = rien)
}

// DefaultParams : scénario de référence (juin, trafic observé, règles actuelles).
func DefaultParams() Params {
	return Params{
		Bathy:  "data/bathymetrie/profondeur_canaries_1000m.asc",
		Routes: "data/trafic/routes.geojson",
		Zones:  "data/zones/zones_reglementees.geojson",
		Dt:     60, Seed: 1, Trafic: 1, Completer: true, Petits: 3.5,
		NObs: 41, Mois: 6, Cetaces: 1, Letalite: "basse", Bruit: true,
	}
}

// Scenario : le monde prêt à être simulé.
type Scenario struct {
	Env     *env.Environment
	Grid    *env.Grid
	Routes  []env.Route
	Agents  []simulation.Agent
	Objects []env.Object
}

// Ordre de création des flottes (pour la reproductibilité).
var typesNavires = []string{env.TypePassager, env.TypeCargo, env.TypePetrolier, env.TypePeche, env.TypeAutre}

// Ports des bateaux d'observation (sud-ouest de Tenerife) et part de la flotte dans chacun [H].
var portsObservation = []struct {
	nom      string
	lon, lat float64
	part     float64
}{
	{"Puerto Colón", -16.737, 28.078, 0.4},
	{"Los Cristianos", -16.719, 28.046, 0.3},
	{"Los Gigantes", -16.842, 28.245, 0.2},
	{"Las Galletas", -16.660, 28.008, 0.1},
}

// Build charge les données puis crée l'environnement, les objets et les agents.
func Build(p Params) (*Scenario, error) {
	out := p.Out
	if out == nil {
		out = io.Discard
	}

	// --- Environnement ---
	grid, err := env.LoadESRIASCII(p.Bathy)
	if err != nil {
		return nil, fmt.Errorf("bathymétrie : %v (lancer depuis server/, voir data/bathymetrie/README.md)", err)
	}
	fmt.Fprintf(out, "Bathymétrie : %d × %d cellules de %.0f m (%s)\n", grid.NX, grid.NY, grid.CellSize, p.Bathy)
	pops := habitatEtEffectifs(grid, p.Mois, p.Cetaces)
	e := env.New(grid, collision.CanarySpecies(), p.Dt, p.Seed)
	e.SetNoiseResponse(p.Bruit)
	switch p.Letalite {
	case "basse", "":
		e.SetLethality(collision.LethalityLow)
	case "haute":
		e.SetLethality(collision.LethalityHigh)
	default:
		return nil, fmt.Errorf("létalité des odontocètes : %q inconnu (basse ou haute)", p.Letalite)
	}
	if p.NoiseMap {
		e.EnableNoiseMap(max(1, int(3600/p.Dt)))
	}

	// --- Objets passifs : routes, ports, zones réglementées ---
	routes, err := env.LoadRoutes(p.Routes)
	if err != nil {
		return nil, fmt.Errorf("routes : %v (voir data/trafic/README.md)", err)
	}
	ports := map[string]bool{}
	for _, r := range routes {
		for k := 1; k < len(r.Waypoints); k++ {
			if !grid.SegmentNavigable(r.Waypoints[k-1], r.Waypoints[k], 0) {
				fmt.Fprintf(out, "⚠ route %s : le tronçon %d traverse une cellule terre\n", r.Name, k)
			}
		}
		ports[r.From] = ports[r.From] || r.FromKind == env.EndPort
		ports[r.To] = ports[r.To] || r.ToKind == env.EndPort
	}
	nPorts := 0
	for _, isPort := range ports {
		if isPort {
			nPorts++
		}
	}
	fmt.Fprintf(out, "Routes : %d (%d ports) depuis %s\n", len(routes), nPorts, p.Routes)
	zones, retirees, err := chargerZones(out, p.Zones, p.LimiteZMPV, routes)
	if err != nil {
		return nil, err
	}
	routes = slices.DeleteFunc(routes, func(r env.Route) bool { return retirees[r.Name] })
	if p.Variantes {
		routes, err = ajouterVariantes(routes, grid, zones)
		if err != nil {
			return nil, err
		}
	}
	var objects []env.Object
	for _, r := range routes {
		objects = append(objects, r)
	}
	for _, z := range zones {
		objects = append(objects, z)
	}
	e.SetObjects(objects) // tout de suite, car les agents regardent les zones à leur création

	// --- Agents : navires, une flotte par type ---
	// Les débits des routes ne couvrent qu'une partie du trafic de la carte (le
	// reste est diffus). Completer les multiplie par le facteur de complétion
	// du type (bilan_couverture.csv) : ça change le nombre de navires, pas les
	// routes choisies.
	if p.Completer {
		for i := range routes {
			routes[i].TripsPerYear *= routes[i].Completion
		}
	}
	var agts []simulation.Agent
	maxKn := 0.0
	flotte := map[string]int{}
	ajoute := func(vt string, n int) {
		for k := 0; k < n; k++ {
			agts = append(agts, agents.NewVesselOfType(vt, fmt.Sprintf("%s_%02d", vt, k+1), e, routes, p.Seed))
		}
		flotte[vt] = n
		maxKn = math.Max(maxKn, agents.Profiles[vt].SpeedMaxKn)
	}
	for _, vt := range typesNavires {
		rs := env.RoutesOfType(routes, vt)
		if len(rs) == 0 {
			continue
		}
		besoin := agents.FleetSize(agents.Profiles[vt], routes)
		n := max(1, int(math.Round(besoin*p.Trafic)))
		trips := 0.0
		for _, r := range rs {
			trips += r.TripsPerYear
		}
		compl := ""
		if p.Completer && rs[0].Completion != 1 {
			compl = fmt.Sprintf(" (complétion ×%.2f)", rs[0].Completion)
		}
		fmt.Fprintf(out, "  %-11s %2d routes, %6.0f trajets/an%s -> flotte estimée %5.1f navires, %d agents\n",
			vt, len(rs), trips, compl, besoin, n)
		ajoute(vt, n)
	}
	// Petits bateaux sans AIS : l'AIS n'est obligatoire qu'au-delà de 15 m pour
	// la pêche, donc on ajoute des petits bateaux à la flotte de pêche.
	if n := int(math.Round((p.Petits - 1) * float64(flotte[env.TypePeche]))); n > 0 {
		fmt.Fprintf(out, "  %-11s sans AIS, (%.1f − 1) × %d bateaux de pêche -> %d agents\n",
			env.TypePetit, p.Petits, flotte[env.TypePeche], n)
		ajoute(env.TypePetit, n)
	}
	// Bateaux d'observation : répartis entre les ports du SO de Tenerife.
	if nTot := p.NObs + p.NObsIllegal; nTot > 0 {
		k := 0
		for i, po := range portsObservation {
			n := int(math.Round(po.part * float64(nTot)))
			if i == len(portsObservation)-1 {
				n = nTot - k
			}
			port := env.Port{Name: po.nom, Pos: env.LonLat(po.lon, po.lat)}
			for j := 0; j < n; j++ {
				k++
				agts = append(agts, agents.NewWhaleWatchingBoat(fmt.Sprintf("%s_%02d", env.TypeObservation, k), e, port, agents.Observation, p.Seed))
			}
		}
		fmt.Fprintf(out, "  %-11s %d bateaux (%d sous licence + %d sans), départs à %v h\n",
			env.TypeObservation, nTot, p.NObs, p.NObsIllegal, agents.Observation.Departures)
		maxKn = math.Max(maxKn, agents.Observation.TransitKnMax)
	}

	// --- Agents : cétacés, placés selon l'habitat ---
	rng := rand.New(rand.NewSource(p.Seed))
	fmt.Fprintf(out, "Cétacés (mois %d) :\n", p.Mois)
	for _, pop := range pops {
		cum := pop.cumul()
		for k := 0; k < pop.n; k++ {
			id := fmt.Sprintf("%s_%03d", pop.espece, k+1)
			agts = append(agts, agents.NewWhale(id, pop.espece, e, pop.placer(grid, rng, cum), p.Seed))
		}
		fmt.Fprintf(out, "  %-14s %4d individus  (référence : %s)\n", pop.espece, pop.n, pop.ref)
		if p.ExportHabitat != "" {
			path := filepath.Join(p.ExportHabitat, "densite_"+pop.espece+".asc")
			if err := WriteASC(path, grid, pop.densite(grid), "%.5g", PrjOf(p.Bathy)); err != nil {
				return nil, err
			}
		}
	}
	if err := e.Validate(maxKn / collision.MsToKnots); err != nil {
		return nil, err
	}
	return &Scenario{Env: e, Grid: grid, Routes: routes, Agents: agts, Objects: objects}, nil
}

// ObservationSummary : nombre de sorties des bateaux d'observation, sorties où
// on a vu au moins un cétacé, et observations. Entre deux pas ou à la fin.
func ObservationSummary(agts []simulation.Agent) (tours, toursOK, sightings int) {
	for _, a := range agts {
		if b, ok := a.(*agents.WhaleWatchingBoat); ok {
			tours, toursOK, sightings = tours+b.Tours, toursOK+b.ToursOK, sightings+b.Sightings
		}
	}
	return
}

// PrjOf renvoie le fichier de projection (.prj) qui accompagne une grille .asc.
func PrjOf(asc string) string { return strings.TrimSuffix(asc, ".asc") + ".prj" }

// WriteASC écrit une couche (une valeur par cellule, terre = -9999) en ESRI
// ASCII avec le format format (par ex. "%.1f"), et copie à côté la projection prj.
func WriteASC(path string, g *env.Grid, v []float64, format, prj string) error {
	if v == nil {
		return fmt.Errorf("aucune donnée à écrire dans %s", path)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "ncols %d\nnrows %d\nxllcorner %.1f\nyllcorner %.1f\ncellsize %.1f\nNODATA_value -9999\n",
		g.NX, g.NY, g.Origin.X, g.Origin.Y, g.CellSize)
	for j := g.NY - 1; j >= 0; j-- {
		for i := 0; i < g.NX; i++ {
			if i > 0 {
				b.WriteByte(' ')
			}
			if g.Depth(env.Cell{I: i, J: j}) <= 0 {
				b.WriteString("-9999")
			} else {
				fmt.Fprintf(&b, format, v[j*g.NX+i])
			}
		}
		b.WriteByte('\n')
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	if p, err := os.ReadFile(prj); err == nil {
		return os.WriteFile(PrjOf(path), p, 0o644)
	}
	return nil
}
