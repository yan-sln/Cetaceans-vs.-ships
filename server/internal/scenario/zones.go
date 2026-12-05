package scenario

import (
	"fmt"
	"io"

	"server/internal/env"
)

// chargerZones lit les zones réglementées et applique la limite de vitesse
// dans la zone maritime particulièrement vulnérable (si limite > 0). Elle
// renvoie les routes à enlever, celles qui passent dans une zone interdite à
// leur type sans y faire escale. Avec les routes AIS actuelles il n'y en a
// aucune, les pétroliers évitent déjà ces zones.
func chargerZones(out io.Writer, path string, limite float64, routes []env.Route) ([]*env.RegulatedZone, map[string]bool, error) {
	if path == "" {
		if limite > 0 {
			return nil, nil, fmt.Errorf("la limite dans la zone vulnérable demande le fichier des zones")
		}
		fmt.Fprintln(out, "Zones réglementées : aucune")
		return nil, nil, nil
	}
	zones, err := env.LoadZones(path)
	if err != nil {
		return nil, nil, fmt.Errorf("zones : %v (voir data/zones/README.md)", err)
	}
	nZMPV := 0
	for _, z := range zones {
		if z.Type == "zmpv" && limite > 0 {
			z.Rules = append(z.Rules, env.ZoneRule{SpeedMaxKn: limite})
			nZMPV++
		}
	}
	if limite > 0 && nZMPV == 0 {
		return nil, nil, fmt.Errorf("aucune zone de type « zmpv » dans %s", path)
	}

	retirees := map[string]bool{}
	for _, r := range routes {
		if z := env.RouteForbidden(r, zones, 250); z != nil {
			fmt.Fprintf(out, "⚠ route %s (%s) retirée : elle traverse « %s » sans y faire escale\n", r.Name, r.VesselType, z.Name)
			retirees[r.Name] = true
		}
	}

	compte := map[string]int{}
	for _, z := range zones {
		compte[z.Type]++
	}
	fmt.Fprintf(out, "Zones réglementées : %d zones à éviter, %d réserves marines (dont %d intégrales), %d ZMPV%s ; %d routes retirées (%s)\n",
		compte["zone_a_eviter"], compte["reserve_marine"]+compte["reserve_integrale"], compte["reserve_integrale"],
		compte["zmpv"], map[bool]string{true: fmt.Sprintf(" limitée à %.0f nœuds", limite), false: ""}[limite > 0],
		len(retirees), path)
	return zones, retirees, nil
}
