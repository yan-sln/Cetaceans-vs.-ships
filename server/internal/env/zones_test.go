package env

import "testing"

func TestZoneContainsAndRules(t *testing.T) {
	// Triangle (0,0) (10,0) (0,10) en km.
	z := NewZone("tri", "test", ZoneEnVigueur, []Vec2{{0, 0}, {10000, 0}, {0, 10000}},
		ZoneRule{Types: []string{TypePetrolier}, NoEntry: true, ExceptPortCall: true},
		ZoneRule{SpeedMaxKn: 12}, ZoneRule{Types: []string{TypePassager}, SpeedMaxKn: 8},
		ZoneRule{Types: []string{TypePeche}, NoFishing: true})
	if !z.Contains(Vec2{2000, 2000}) || z.Contains(Vec2{8000, 8000}) || z.Contains(Vec2{-1, 5}) {
		t.Fatal("Contains incorrect")
	}
	if kn, ok := z.SpeedLimit(TypeCargo); !ok || kn != 12 {
		t.Fatalf("cargo : %v %v", kn, ok)
	}
	if kn, _ := z.SpeedLimit(TypePassager); kn != 8 {
		t.Fatalf("passager : la plus stricte doit l'emporter, %v", kn)
	}
	if !z.Forbids(TypePetrolier, false) || z.Forbids(TypePetrolier, true) || z.Forbids(TypeCargo, false) {
		t.Fatal("Forbids incorrect")
	}
	if !z.ForbidsFishing(TypePeche) || z.ForbidsFishing(TypePetit) {
		t.Fatal("ForbidsFishing incorrect")
	}
}

func TestRouteForbidden(t *testing.T) {
	z := RectZone("zone à éviter", Vec2{10000, -5000}, Vec2{20000, 5000},
		ZoneRule{Types: []string{TypePetrolier}, NoEntry: true, ExceptPortCall: true})
	zs := []*RegulatedZone{z}
	transit := Route{Name: "t", VesselType: TypePetrolier, FromKind: EndBord, ToKind: EndBord,
		Waypoints: []Vec2{{0, 0}, {30000, 0}}}
	if RouteForbidden(transit, zs, 250) != z {
		t.Fatal("un pétrolier en transit doit être refusé")
	}
	escale := transit
	escale.ToKind, escale.Waypoints = EndPort, []Vec2{{0, 0}, {15000, 0}}
	if RouteForbidden(escale, zs, 250) != nil {
		t.Fatal("l'escale dans un port de la zone doit être permise")
	}
	cargo := transit
	cargo.VesselType = TypeCargo
	if RouteForbidden(cargo, zs, 250) != nil {
		t.Fatal("la règle ne vise que les pétroliers")
	}
	// Segment qui coupe un coin de la zone sans y avoir de point de passage.
	coin := Route{Name: "c", VesselType: TypePetrolier, FromKind: EndBord, ToKind: EndBord,
		Waypoints: []Vec2{{9000, -9000}, {14000, 9000}}}
	if RouteForbidden(coin, zs, 250) != z {
		t.Fatal("le contrôle doit échantillonner les tronçons")
	}
}

// Les zones du dépôt : fichier lisible, polygones en mer autour des Canaries.
func TestLoadZonesFile(t *testing.T) {
	zs, err := LoadZones("../../data/zones/zones_reglementees.geojson")
	if err != nil {
		t.Fatal(err)
	}
	if len(zs) < 10 {
		t.Fatalf("%d zones seulement", len(zs))
	}
	tenerife := LonLat(-16.85, 28.10) // au large de Los Gigantes / Puerto Santiago
	found := false
	for _, z := range zs {
		if z.Type == "zone_a_eviter" && z.Contains(tenerife) {
			found = true
			if !z.Forbids(TypePetrolier, false) || z.Forbids(TypeCargo, false) {
				t.Fatal("règle de la zone à éviter de Tenerife incorrecte")
			}
		}
		if z.Name == "Réserve intégrale de La Palma" {
			if kn, ok := z.SpeedLimit(TypeObservation); !ok || kn != 10 {
				t.Fatalf("La Palma : %v %v", kn, ok)
			}
		}
	}
	if !found {
		t.Fatal("le SO de Tenerife doit être dans la zone à éviter")
	}
}
