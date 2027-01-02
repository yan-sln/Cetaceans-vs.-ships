package scenario

import (
	"fmt"
	"slices"

	"server/internal/env"
)

// On garde les ports et les approches de chaque ligne. Seule la partie au large
// change. Ces détours sont des hypothèses de simulation, hors données AIS.
func ajouterVariantes(routes []env.Route, grid *env.Grid, zones []*env.RegulatedZone) ([]env.Route, error) {
	out := slices.Clone(routes)
	for _, v := range []struct {
		id, base   string
		debut, fin int
		lon, lat   float64
	}{
		{"route_A", "passager_02", 3, 8, -15.91, 28.32}, // Santa Cruz - Agaete
		{"route_B", "passager_03", 2, 9, -16.89, 27.99}, // La Gomera - Los Cristianos
		{"route_C", "passager_05", 6, 21, -14.90, 27.99}, // Las Palmas - Morro Jable
	} {
		i := slices.IndexFunc(out, func(r env.Route) bool { return r.Name == v.base })
		if i < 0 || out[i].VesselType != env.TypePassager || len(out[i].Waypoints) <= v.fin {
			return nil, fmt.Errorf("ligne de départ invalide pour %s : %s", v.id, v.base)
		}
		if slices.ContainsFunc(out, func(r env.Route) bool { return r.Name == v.id }) {
			return nil, fmt.Errorf("route déjà présente : %s", v.id)
		}
		alt := out[i]
		alt.Name, alt.Source = v.id, "simulation"
		points := alt.Waypoints
		detour := env.LonLat(v.lon, v.lat)
		if !grid.SegmentNavigable(points[v.debut], detour, 0) ||
			!grid.SegmentNavigable(detour, points[v.fin], 0) {
			return nil, fmt.Errorf("détour non navigable : %s", v.id)
		}
		alt.Waypoints = append(slices.Clone(points[:v.debut+1]), detour)
		alt.Waypoints = append(alt.Waypoints, points[v.fin:]...)
		if z := env.RouteForbidden(alt, zones, 250); z != nil {
			return nil, fmt.Errorf("%s traverse une zone interdite : %s", v.id, z.Name)
		}
		// On partage le trafic de la ligne pour éviter de le compter deux fois.
		alt.TripsPerYear *= 0.5
		out[i].TripsPerYear -= alt.TripsPerYear
		out = append(out, alt)
	}
	return out, nil
}
