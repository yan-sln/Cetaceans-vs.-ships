package env

import (
	"encoding/json"
	"fmt"
	"os"
)

// Types de navires (mêmes catégories AIS que les cartes de densité EMSA).
const (
	TypeCargo     = "cargo"
	TypePetrolier = "petrolier"
	TypePassager  = "passager"
	TypePeche     = "peche"
	TypeAutre     = "autre"

	// Ceux-là ne sont pas dans les cartes AIS :
	TypeObservation = "observation" // bateaux d'observation des cétacés (whale watching)
	TypePetit       = "petit"       // petits bateaux sans AIS (pêche artisanale, plaisance)
)

// Type d'extrémité d'une route.
const (
	EndPort = "port" // port nommé
	EndBord = "bord" // bord de la zone d'étude, là où le navire entre ou sort
	EndZone = "zone" // zone au large très fréquentée (pêche, mouillage...)
)

// Route : objet passif, tiré des densités de trafic. Les points sont en
// UTM 28N comme tout le reste.
type Route struct {
	Name         string
	VesselType   string // seul ce type de navire prend la route
	From, To     string // nom de l'extrémité (port, bord_3, zone_2...)
	FromKind     string // EndPort, EndBord, EndZone
	ToKind       string
	TripsPerYear float64 // trajets par an, d'après les horaires (ferries) ou l'ajustement sur l'AIS
	Source       string  // "horaires" ou "ajustement"
	Completion   float64 // km x trajets de la carte / km x trajets des routes du type (1 si absent)
	Waypoints    []Vec2
}

func (r Route) ID() string   { return r.Name }
func (r Route) Kind() string { return "route" }

// Length renvoie la longueur de la route (m).
func (r Route) Length() float64 {
	l := 0.0
	for i := 1; i < len(r.Waypoints); i++ {
		l += r.Waypoints[i-1].Dist(r.Waypoints[i])
	}
	return l
}

// Reversed renvoie la même route parcourue dans l'autre sens.
func (r Route) Reversed() Route {
	out := r
	out.From, out.To = r.To, r.From
	out.FromKind, out.ToKind = r.ToKind, r.FromKind
	out.Waypoints = make([]Vec2, len(r.Waypoints))
	for i, p := range r.Waypoints {
		out.Waypoints[len(r.Waypoints)-1-i] = p
	}
	return out
}

// LoadRoutes lit routes.geojson. Les lignes sont
// en lon/lat WGS84 et on les passe en UTM 28N.
func LoadRoutes(path string) ([]Route, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fc struct {
		Features []struct {
			Properties struct {
				ID                string  `json:"id"`
				Type              string  `json:"type"`
				Origine           string  `json:"origine"`
				NatureOrigine     string  `json:"nature_origine"`
				Destination       string  `json:"destination"`
				NatureDestination string  `json:"nature_destination"`
				TrajetsAn         float64 `json:"trajets_an"`
				Source            string  `json:"source"`
				Completion        float64 `json:"facteur_completion"`
			} `json:"properties"`
			Geometry struct {
				Type        string       `json:"type"`
				Coordinates [][2]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("%s : %v", path, err)
	}
	routes := make([]Route, 0, len(fc.Features))
	for _, f := range fc.Features {
		p := f.Properties
		if f.Geometry.Type != "LineString" || len(f.Geometry.Coordinates) < 2 {
			return nil, fmt.Errorf("%s : route %q sans géométrie LineString valide", path, p.ID)
		}
		r := Route{Name: p.ID, VesselType: p.Type, From: p.Origine, To: p.Destination,
			FromKind: p.NatureOrigine, ToKind: p.NatureDestination, TripsPerYear: p.TrajetsAn,
			Source: p.Source, Completion: p.Completion}
		if r.Completion <= 0 {
			r.Completion = 1
		}
		for _, c := range f.Geometry.Coordinates {
			r.Waypoints = append(r.Waypoints, LonLat(c[0], c[1]))
		}
		routes = append(routes, r)
	}
	return routes, nil
}

// RoutesOfType garde les routes d'un type de navire.
func RoutesOfType(routes []Route, vesselType string) []Route {
	var out []Route
	for _, r := range routes {
		if r.VesselType == vesselType {
			out = append(out, r)
		}
	}
	return out
}
