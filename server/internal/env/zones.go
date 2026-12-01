package env

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
)

// Statut d'une zone réglementée.
const (
	ZoneEnVigueur = "en_vigueur" // règles appliquées par défaut
	ZoneScenario  = "scenario"   // zone réelle mais sans limite de vitesse en vigueur (pour les scénarios)
)

// ZoneRule : règle d'une zone pour certains types de navires.
type ZoneRule struct {
	Types          []string // types concernés (vide = tous)
	NoEntry        bool     // navigation interdite
	ExceptPortCall bool     // sauf pour un navire qui fait escale dans un port de la zone
	SpeedMaxKn     float64  // vitesse maximale (0 = pas de limite)
	NoFishing      bool     // pas le droit de s'arrêter pour pêcher dans la zone
}

// AppliesTo indique si la règle vise ce type de navire.
func (r ZoneRule) AppliesTo(vesselType string) bool {
	return len(r.Types) == 0 || slices.Contains(r.Types, vesselType)
}

// RegulatedZone : polygone (en UTM 28N) où des règles s'appliquent aux navires,
// par exemple les zones à éviter de l'OMI ou les réserves marines. Un navire
// voit la zone où il est (limite de vitesse, pêche).
type RegulatedZone struct {
	Name, Type, Status, Source string
	Ring                       []Vec2 // anneau fermé ou non
	Rules                      []ZoneRule
	min, max                   Vec2
}

func (z *RegulatedZone) ID() string   { return z.Name }
func (z *RegulatedZone) Kind() string { return "zone_reglementee" }

// NewZone crée une zone et calcule son emprise.
func NewZone(name, typ, status string, ring []Vec2, rules ...ZoneRule) *RegulatedZone {
	z := &RegulatedZone{Name: name, Type: typ, Status: status, Ring: ring, Rules: rules}
	z.min = Vec2{X: math.Inf(1), Y: math.Inf(1)}
	z.max = Vec2{X: math.Inf(-1), Y: math.Inf(-1)}
	for _, p := range ring {
		z.min = Vec2{X: math.Min(z.min.X, p.X), Y: math.Min(z.min.Y, p.Y)}
		z.max = Vec2{X: math.Max(z.max.X, p.X), Y: math.Max(z.max.Y, p.Y)}
	}
	return z
}

// RectZone : zone rectangulaire (tests, scénarios simples).
func RectZone(name string, min, max Vec2, rules ...ZoneRule) *RegulatedZone {
	return NewZone(name, "rectangle", ZoneEnVigueur,
		[]Vec2{min, {X: max.X, Y: min.Y}, max, {X: min.X, Y: max.Y}}, rules...)
}

// Contains : point dans le polygone (lancer de rayon, on teste l'emprise avant).
func (z *RegulatedZone) Contains(p Vec2) bool {
	if p.X < z.min.X || p.X > z.max.X || p.Y < z.min.Y || p.Y > z.max.Y {
		return false
	}
	in := false
	n := len(z.Ring)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		a, b := z.Ring[i], z.Ring[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

// SpeedLimit renvoie la limite la plus stricte de la zone pour ce type.
func (z *RegulatedZone) SpeedLimit(vesselType string) (kn float64, ok bool) {
	for _, r := range z.Rules {
		if r.SpeedMaxKn > 0 && r.AppliesTo(vesselType) && (!ok || r.SpeedMaxKn < kn) {
			kn, ok = r.SpeedMaxKn, true
		}
	}
	return
}

// Forbids dit si la zone est interdite à ce type. portCall veut dire que le
// navire fait escale dans un port de la zone.
func (z *RegulatedZone) Forbids(vesselType string, portCall bool) bool {
	for _, r := range z.Rules {
		if r.NoEntry && r.AppliesTo(vesselType) && !(r.ExceptPortCall && portCall) {
			return true
		}
	}
	return false
}

// ForbidsFishing indique si la pêche y est interdite à ce type.
func (z *RegulatedZone) ForbidsFishing(vesselType string) bool {
	for _, r := range z.Rules {
		if r.NoFishing && r.AppliesTo(vesselType) {
			return true
		}
	}
	return false
}

// LoadZones lit zones_reglementees.geojson (voir data/zones/README.md).
// Les polygones sont en lon/lat WGS84 et on les passe en UTM 28N.
func LoadZones(path string) ([]*RegulatedZone, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fc struct {
		Features []struct {
			Properties struct {
				Nom    string `json:"nom"`
				Type   string `json:"type"`
				Statut string `json:"statut"`
				Source string `json:"source"`
				Regles []struct {
					Types          []string `json:"types"`
					Interdit       bool     `json:"interdit"`
					SaufEscale     bool     `json:"sauf_escale"`
					VitesseMaxKn   float64  `json:"vitesse_max_kn"`
					PecheInterdite bool     `json:"peche_interdite"`
				} `json:"regles"`
			} `json:"properties"`
			Geometry struct {
				Type        string         `json:"type"`
				Coordinates [][][2]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("%s : %v", path, err)
	}
	var zones []*RegulatedZone
	for _, f := range fc.Features {
		p := f.Properties
		if f.Geometry.Type != "Polygon" || len(f.Geometry.Coordinates) == 0 || len(f.Geometry.Coordinates[0]) < 4 {
			return nil, fmt.Errorf("%s : zone %q sans polygone valide", path, p.Nom)
		}
		var ring []Vec2
		for _, c := range f.Geometry.Coordinates[0] {
			ring = append(ring, LonLat(c[0], c[1]))
		}
		var rules []ZoneRule
		for _, r := range p.Regles {
			rules = append(rules, ZoneRule{Types: r.Types, NoEntry: r.Interdit, ExceptPortCall: r.SaufEscale,
				SpeedMaxKn: r.VitesseMaxKn, NoFishing: r.PecheInterdite})
		}
		z := NewZone(p.Nom, p.Type, p.Statut, ring, rules...)
		z.Source = p.Source
		zones = append(zones, z)
	}
	return zones, nil
}

// RouteForbidden renvoie la première zone interdite au type de la route que
// celle-ci traverse (on teste tous les step m), ou nil. Si un bout de la route
// est un port dans la zone, on considère que c'est une escale.
func RouteForbidden(r Route, zones []*RegulatedZone, step float64) *RegulatedZone {
	first, last := r.Waypoints[0], r.Waypoints[len(r.Waypoints)-1]
	for _, z := range zones {
		portCall := (r.FromKind == EndPort && z.Contains(first)) || (r.ToKind == EndPort && z.Contains(last))
		if !z.Forbids(r.VesselType, portCall) {
			continue
		}
		for k := 1; k < len(r.Waypoints); k++ {
			a, b := r.Waypoints[k-1], r.Waypoints[k]
			n := max(1, int(math.Ceil(a.Dist(b)/step)))
			for s := 0; s <= n; s++ {
				if z.Contains(a.Lerp(b, float64(s)/float64(n))) {
					return z
				}
			}
		}
	}
	return nil
}
