// Calcul en lot, sans interface. On construit le scénario des Canaries
// (internal/scenario), on le simule sur la durée demandée, puis on affiche un
// bilan et on écrit un journal CSV. Ça sert à comparer des scénarios et des graines.
//
// Exemples (à lancer depuis server/) :
//
//	go run ./cmd/batch                         # référence, 7 jours
//	go run ./cmd/batch -limite-zmpv 10         # 10 nœuds max dans la ZMPV
//	go run ./cmd/batch -ship-speed 10          # 10 nœuds max pour tous les navires
//	go run ./cmd/batch -days 30 -seed 3 -csv resultats.csv
//	go run ./cmd/batch -observation-illegaux 70  # avec des bateaux d'observation sans licence
//	go run ./cmd/batch -completer=false -petits 1 -observation 0   # seulement le trafic AIS
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"server/internal/scenario"
	"server/internal/simulation"
)

func main() {
	d := scenario.DefaultParams()
	p := d
	flag.StringVar(&p.Bathy, "bathy", d.Bathy, "grille de profondeur ESRI ASCII (UTM 28N)")
	flag.StringVar(&p.Routes, "routes", d.Routes, "routes de navires par type (GeoJSON)")
	flag.StringVar(&p.Zones, "zones", d.Zones, "zones réglementées (GeoJSON) : zones à éviter de l'OMI, réserves marines (vide = aucune)")
	flag.Float64Var(&p.Trafic, "trafic", d.Trafic, "facteur multiplicatif sur la taille des flottes (1 = trafic AIS observé)")
	flag.Float64Var(&p.Dt, "dt", d.Dt, "pas de temps (s) ; doit rester < taille de cellule / vitesse max")
	flag.Int64Var(&p.Seed, "seed", d.Seed, "graine aléatoire (même graine = même résultat)")
	flag.Float64Var(&p.LimiteZMPV, "limite-zmpv", d.LimiteZMPV, "scénario : vitesse maximale (nœuds) de tous les navires dans la zone maritime particulièrement vulnérable des Canaries (0 = aucune, comme aujourd'hui)")
	flag.BoolVar(&p.Completer, "completer", d.Completer, "appliquer le facteur de complétion de chaque type (trafic de la carte non porté par les routes)")
	flag.Float64Var(&p.Petits, "petits", d.Petits, "facteur de correction des petits navires sans AIS : flotte « petit » = (facteur − 1) × flotte de pêche (1 = aucun)")
	flag.IntVar(&p.NObs, "observation", d.NObs, "bateaux d'observation des cétacés sous licence (SO Tenerife)")
	flag.IntVar(&p.NObsIllegal, "observation-illegaux", d.NObsIllegal, "bateaux d'observation sans licence (estimation associative : ~70)")
	flag.IntVar(&p.Mois, "mois", d.Mois, "mois simulé (1–12) : présence saisonnière du rorqual de Bryde")
	flag.Float64Var(&p.Cetaces, "cetaces", d.Cetaces, "multiplicateur des effectifs de cétacés (analyse de sensibilité)")
	flag.StringVar(&p.Letalite, "letalite-odontocetes", d.Letalite, "létalité du globicéphale et du Cuvier, hors domaine du GLM : basse (GLM tel quel) ou haute (collision avec un navire ≥ 19,8 m toujours mortelle) ; utilisée pour les tirages, les deux fourchettes sont toujours affichées")
	flag.BoolVar(&p.Bruit, "bruit", d.Bruit, "les cétacés fuient le bruit des navires (false : exposition calculée, sans réaction)")
	flag.StringVar(&p.ExportHabitat, "export-habitat", "", "dossier où écrire la densité attendue de chaque espèce (ESRI ASCII, individus/km²)")
	days := flag.Float64("days", 7, "durée simulée (jours)")
	shipSpeed := flag.Float64("ship-speed", 0, "vitesse maximale (nœuds) de tous les navires, partout (0 = aucune) ; même effet que le paramètre ship_speed du serveur")
	csvPath := flag.String("csv", "simulation.csv", "fichier CSV du journal (vide = pas de journal)")
	printHours := flag.Float64("print-hours", 24, "affichage tous les N heures simulées")
	exportBruit := flag.String("export-bruit", "", "fichier ESRI ASCII où écrire le bruit moyen des navires (dB re 1 µPa), échantillonné toutes les heures")
	flag.Parse()

	p.Out = os.Stdout
	p.NoiseMap = *exportBruit != ""
	sc, err := scenario.Build(p)
	if err != nil {
		log.Fatal(err)
	}
	if *shipSpeed < 0 {
		log.Fatal("-ship-speed doit être positif ou nul")
	}
	sc.Env.SetGlobalSpeedLimit(*shipSpeed)

	cfg := simulation.Config{
		MaxStep:    int(*days * 86400 / p.Dt),
		PrintEvery: int(*printHours * 3600 / p.Dt),
		Out:        os.Stdout,
	}
	if *csvPath != "" {
		f, err := os.Create(*csvPath)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		cfg.LogWriter = f
	}
	var scen []string
	if p.LimiteZMPV > 0 {
		scen = append(scen, fmt.Sprintf("%.0f nœuds dans la zone maritime particulièrement vulnérable", p.LimiteZMPV))
	}
	if *shipSpeed > 0 {
		scen = append(scen, fmt.Sprintf("%.0f nœuds partout", *shipSpeed))
	}
	if len(scen) == 0 {
		scen = []string{"vitesses réglementaires"}
	}
	fmt.Printf("Scénario : %s, %d agents, %.0f jours, dt = %.0f s, graine %d\n",
		strings.Join(scen, ", "), len(sc.Agents), *days, p.Dt, p.Seed)
	simulation.NewSimulation(sc.Env, sc.Agents, sc.Objects, cfg).Run()

	if *exportBruit != "" {
		if err := scenario.WriteASC(*exportBruit, sc.Grid, sc.Env.NoiseMap(), "%.1f", scenario.PrjOf(p.Bathy)); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Bruit moyen ->", *exportBruit)
	}
	if tours, ok, vus := scenario.ObservationSummary(sc.Agents); tours > 0 {
		fmt.Printf("Observation : %d sorties, %.0f %% avec au moins un cétacé, %.1f observations par sortie\n",
			tours, 100*float64(ok)/float64(tours), float64(vus)/float64(tours))
	}
}
