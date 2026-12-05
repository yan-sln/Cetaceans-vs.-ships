// Package collision contient le modèle de risque de collision navire-cétacé.
// On reprend le modèle de Blondin et al. (2025) en suivant leur code R
// (SEFSC/VesselStrikeRiskModel) et la courbe de létalité de Garrison et al. (2025).
//
// Pour un navire et un cétacé dans la même cellule, on enchaîne :
// rencontre -> cétacé assez près de la surface -> pas d'évitement -> collision -> mort ou non.
//
// Unités : mètres et m/s, sauf quand c'est écrit nœuds.
package collision

import (
	"math"
	"math/rand"
)

const MsToKnots = 1.94384 // 1 m/s = 1.94384 nœuds

// Classes de navires (mêmes seuils que dans le code R)

type SizeClass int

const (
	ClassS  SizeClass = iota // moins de 40 ft (12,2 m), classe de référence du GLM
	ClassM                   // 40 à 65 ft (12,2 à 19,8 m)
	ClassL                   // 65 à 350 ft (19,8 à 106,7 m)
	ClassXL                  // plus de 350 ft (106,7 m) : les gros navires de commerce
)

func (c SizeClass) String() string { return [...]string{"S", "M", "L", "XL"}[c] }

// ClassFromLength donne la classe d'un navire à partir de sa longueur (m).
func ClassFromLength(loa float64) SizeClass {
	switch {
	case loa >= 106.68:
		return ClassXL
	case loa >= 19.812:
		return ClassL
	case loa >= 12.192:
		return ClassM
	default:
		return ClassS
	}
}

// Draft renvoie le tirant d'eau qu'on prend pour chaque classe : 5 m, ou 15 m
// pour les XL. On s'en sert aussi pour choisir la couche de P_surface.
func (c SizeClass) Draft() float64 {
	if c == ClassXL {
		return 15
	}
	return 5
}

// StrikeZoneDepth : profondeur jusqu'où l'animal peut être touché. C'est le
// tirant d'eau, doublé pour les XL à cause de l'hélice (éq. 4 de l'article).
func (c SizeClass) StrikeZoneDepth() float64 {
	if c == ClassXL {
		return 2 * c.Draft()
	}
	return c.Draft()
}

// Paramètres d'une espèce (par défaut ceux de la baleine franche)

type Species struct {
	Name            string
	LengthMean      float64 // m
	LengthSD        float64 // m
	WidthOverLength float64 // ratio largeur/longueur (3.5/14.5 dans le code R)
	Height          float64 // m, hauteur du corps (3 m pour la baleine franche)
	SpeedShape      float64 // forme k de la Weibull pour la vitesse de nage
	SpeedScale      float64 // échelle de la Weibull, en m/s
	DescentMin      float64 // m/s
	DescentMax      float64 // m/s
	ReactDistMin    float64 // m, distance de réaction au navire
	ReactDistMax    float64 // m
	// Part du temps passée au-dessus de 5 m et de 15 m, pour chaque état
	// (ou chaque zone dans l'article). Par ex. "alimentation", "repos".
	PropAbove5  map[string]float64
	PropAbove15 map[string]float64
	// Part du temps passée dans chaque état (la somme fait 1). Sert à régler
	// la chaîne de Markov de l'agent. Optionnel.
	StateBudget map[string]float64
	// États où l'animal ne réagit pas du tout au navire (pas d'évitement).
	Unresponsive map[string]bool

	// Réaction au bruit (utilisée dans agents.Whale). Chaque animal tire son
	// propre seuil (loi normale, en dB re 1 µPa), ce qui redonne la courbe
	// dose-réponse de l'espèce. Un seuil à 0 veut dire pas de réaction.
	NoiseThresholdMean, NoiseThresholdSD float64
	FleeSpeed                            float64 // m/s pendant la fuite
	FleeMin                              float64 // s, durée minimale d'une fuite
	IsHumpback                           bool    // le GLM de létalité distingue la baleine à bosse

	// Vrai pour les petites espèces (4 à 6 m) : le GLM de létalité a été fait
	// sur des grandes baleines, donc on ne peut pas trop s'y fier. On encadre :
	// en bas le GLM tel quel, en haut toute collision avec un navire L ou XL
	// est mortelle [H]. Voir PLethalFor.
	LethalityOutOfDomain bool
}

// Hypothèse de létalité pour les espèces où le GLM ne s'applique pas.
type LethalityBound int

const (
	LethalityLow  LethalityBound = iota // GLM de Garrison tel quel
	LethalityHigh                       // L et XL : collision toujours mortelle [H]
)

func (b LethalityBound) String() string { return [...]string{"basse", "haute"}[b] }

// PLethalFor renvoie la probabilité de mort en cas de collision. Pour les
// espèces couvertes par le GLM, les deux hypothèses donnent la même chose.
func (sp Species) PLethalFor(speedKnots float64, c SizeClass, bound LethalityBound) float64 {
	if sp.LethalityOutOfDomain && bound == LethalityHigh && c >= ClassL {
		return 1
	}
	return PLethal(speedKnots, c, sp.IsHumpback)
}

// WeibullScaleForMean calcule l'échelle d'une Weibull de forme k pour avoir
// la moyenne voulue (moyenne = échelle * Gamma(1 + 1/k)).
func WeibullScaleForMean(mean, k float64) float64 {
	return mean / math.Gamma(1+1/k)
}

// RightWhaleDefaults : valeurs de Blondin et al. (2025) pour la baleine franche.
func RightWhaleDefaults() Species {
	return Species{
		Name: "Eubalaena glacialis", LengthMean: 13.5, LengthSD: 0.61,
		WidthOverLength: 3.5 / 14.5, Height: 3.0,
		SpeedShape: 1.48, SpeedScale: 0.43,
		DescentMin: 0.81, DescentMax: 2.0,
		ReactDistMin: 10, ReactDistMax: 1200,
		PropAbove5:  map[string]float64{"Southeast": 0.564, "CapeCodBay": 0.910, "MidAtlantic": 0.876, "Northeast": 0.392},
		PropAbove15: map[string]float64{"Southeast": 0.930, "CapeCodBay": 0.953, "MidAtlantic": 0.969, "Northeast": 0.587},
	}
}

// 1. Taux de rencontre (modèle 2D de Martin et al. 2016)

// jIntegral calcule l'intégrale J(alpha) du modèle de Martin, avec Simpson.
func jIntegral(alpha float64) float64 {
	const n = 256 // doit être pair pour Simpson
	h := 2 * math.Pi / n
	f := func(t float64) float64 { return math.Sqrt(math.Max(0, 1-alpha*math.Cos(t))) }
	s := f(0) + f(2*math.Pi)
	for i := 1; i < n; i++ {
		w := 2.0
		if i%2 == 1 {
			w = 4.0
		}
		s += w * f(float64(i)*h)
	}
	return s * h / 3 / (2 * math.Pi)
}

// EncounterRate renvoie le nombre de rencontres par seconde entre un navire et
// un cétacé qui bougent au hasard dans une cellule d'aire S (m²) :
//
//	lambda = (2r/S) * sqrt(vw² + vb²) * J(alpha), avec alpha = 2*vw*vb / (vw² + vb²)
//
// r est le rayon critique du cétacé, sqrt(L*W/pi). Le code R n'utilise pas celui
// du navire. Sur un pas dt, on attend lambda*dt rencontres en moyenne.
func EncounterRate(vBoat, vWhale, r, cellArea float64) float64 {
	sum2 := vWhale*vWhale + vBoat*vBoat
	if sum2 == 0 {
		return 0
	}
	// alpha ne devrait pas dépasser 1, mais avec les arrondis on peut avoir un
	// peu plus quand vb = vw (bateau qui suit l'animal), donc on plafonne.
	alpha := math.Min(1, 2*vWhale*vBoat/sum2)
	return (2 * r / cellArea) * math.Sqrt(sum2) * jIntegral(alpha)
}

// CriticalRadius = sqrt(L*W/pi) : rayon d'un disque de même aire que l'animal vu de face.
func CriticalRadius(length, width float64) float64 {
	return math.Sqrt(length * width / math.Pi)
}

// 2. Probabilité que le cétacé soit à la profondeur du navire

// PropAtStrikeDepth renvoie la part du temps passée au-dessus du tirant d'eau
// de la classe (5 m ou 15 m) pour cette zone.
func (sp Species) PropAtStrikeDepth(zone string, c SizeClass) float64 {
	if c.Draft() >= 15 {
		return sp.PropAbove15[zone]
	}
	return sp.PropAbove5[zone]
}

// 3. Évitement par plongée (d'après McKenna et al. 2015, éq. 2 à 4)

// Avoids tire au hasard si le cétacé arrive à plonger sous la zone de frappe.
// Il descend jusqu'à z0 + v_descente * (d_réaction / v_navire), avec z0 tiré
// entre 0 et le tirant d'eau. Il évite le navire si le fond est assez profond
// (plus que zone de frappe + hauteur du corps) et s'il descend plus bas que la
// zone de frappe.
//
// Petite différence : l'article parle de zone + hauteur, mais le code R compare
// seulement à la zone de frappe. On a suivi le code.
func (sp Species) Avoids(rng *rand.Rand, vBoat float64, c SizeClass, bottomDepth float64) bool {
	if vBoat <= 0 {
		return true
	}
	z0 := rng.Float64() * c.Draft()
	descent := sp.DescentMin + rng.Float64()*(sp.DescentMax-sp.DescentMin)
	react := sp.ReactDistMin + rng.Float64()*(sp.ReactDistMax-sp.ReactDistMin)
	zone := c.StrikeZoneDepth()
	reached := z0 + descent*(react/vBoat)
	return bottomDepth > zone+sp.Height && reached > zone
}

// AvoidProbability donne la probabilité moyenne d'évitement, sans tirage : on
// intègre sur z0, la vitesse de descente et la distance de réaction (toutes
// uniformes). Elle sert pour l'espérance, Avoids sert pour les tirages.
func (sp Species) AvoidProbability(vBoat float64, c SizeClass, bottomDepth float64) float64 {
	zone := c.StrikeZoneDepth()
	if bottomDepth <= zone+sp.Height {
		return 0
	}
	if vBoat <= 0 {
		return 1
	}
	const n = 64
	D := c.Draft()
	sum := 0.0
	for i := 0; i < n; i++ {
		d := sp.DescentMin + (float64(i)+0.5)/n*(sp.DescentMax-sp.DescentMin)
		for j := 0; j < n; j++ {
			r := sp.ReactDistMin + (float64(j)+0.5)/n*(sp.ReactDistMax-sp.ReactDistMin)
			// P(z0 > zone - d*r/v) avec z0 uniforme entre 0 et D
			need := zone - d*r/vBoat
			sum += math.Min(1, math.Max(0, (D-need)/D))
		}
	}
	return sum / (n * n)
}

// 4. Létalité (GLM logistique de Garrison et al. 2025)

// Coefficients du modèle final de Garrison et al. 2025 (tableau 3).
// Le modèle est vitesse + classe + bosse + vitesse x bosse, donc :
// logit(p) = b0 + bv*v_noeuds + b_classe + b_HB*[bosse] + b_vHB*v*[bosse]
// Références : classe S, et toutes les espèces sauf la baleine à bosse.
// Ici "létal" veut dire blessure grave ou mort, comme dans l'article.
// Pour vérifier (tableau 4, 10 nœuds, hors bosse) : S 0,389 ; M 0,416 ; L 0,541 ; XL 0,886.
//
// Avant on utilisait l'ancienne version du dépôt de Blondin
// (LethalityCurveGLM_26Apr24.RDS), qui donnait environ 25 % de trop pour la classe M.
const (
	betaIntercept = -1.744
	betaSpeed     = 0.129
	betaM         = 0.113
	betaL         = 0.617
	betaXL        = 2.498
	betaHumpback  = -0.139
	betaSpeedHB   = -0.103
)

// PLethal renvoie la probabilité de mort en cas de collision (vitesse en nœuds).
func PLethal(speedKnots float64, c SizeClass, humpback bool) float64 {
	x := betaIntercept + betaSpeed*speedKnots
	switch c {
	case ClassM:
		x += betaM
	case ClassL:
		x += betaL
	case ClassXL:
		x += betaXL
	}
	if humpback {
		x += betaHumpback + betaSpeedHB*speedKnots
	}
	return 1 / (1 + math.Exp(-x))
}

// 5. On assemble tout : un pas de temps pour un couple (navire, cétacé)

// Outcome dit ce qui s'est passé pendant le pas. On garde chaque étape à part
// pour les indicateurs (rencontres, collisions, évitements, morts).
type Outcome struct {
	Encounter  bool // à moins d'un rayon critique
	AtDepth    bool // dans la tranche d'eau du navire
	Avoided    bool // a plongé à temps
	Collision  bool // Encounter && AtDepth && !Avoided
	Lethal     bool // collision et tirage de létalité positif
	PEncounter float64
}

// Pair : ce qu'on a besoin de savoir sur le couple au moment du test.
type Pair struct {
	VBoat       float64 // m/s
	Class       SizeClass
	VWhale      float64 // m/s, vitesse du cétacé à ce pas
	WhaleLength float64
	Zone        string         // état du cétacé (ou zone), sert de clé pour PropAbove5/15
	BottomDepth float64        // m, positif
	CellArea    float64        // m²
	Lethality   LethalityBound // hypothèse choisie pour les espèces hors du GLM
}

// Expectation : probabilités de la chaîne sur un pas, sans tirage. Leur somme
// sur la simulation donne des indicateurs qui varient peu d'une graine à l'autre.
type Expectation struct {
	Encounter, Collision float64
	DeathLow, DeathHigh  float64 // mort, avec chacune des deux hypothèses de létalité
}

// Death renvoie la probabilité de mort avec l'hypothèse b.
func (x Expectation) Death(b LethalityBound) float64 {
	if b == LethalityHigh {
		return x.DeathHigh
	}
	return x.DeathLow
}

// Expect calcule les probabilités de la même chaîne que Step, sans tirage.
func Expect(sp Species, p Pair, dt float64) Expectation {
	var x Expectation
	r := CriticalRadius(p.WhaleLength, p.WhaleLength*sp.WidthOverLength)
	x.Encounter = math.Min(1, EncounterRate(p.VBoat, p.VWhale, r, p.CellArea)*dt)
	pAvoid := 0.0
	if !sp.Unresponsive[p.Zone] {
		pAvoid = sp.AvoidProbability(p.VBoat, p.Class, p.BottomDepth)
	}
	x.Collision = x.Encounter * sp.PropAtStrikeDepth(p.Zone, p.Class) * (1 - pAvoid)
	kn := p.VBoat * MsToKnots
	x.DeathLow = x.Collision * sp.PLethalFor(kn, p.Class, LethalityLow)
	x.DeathHigh = x.Collision * sp.PLethalFor(kn, p.Class, LethalityHigh)
	return x
}

// Step fait toute la chaîne sur dt secondes.
func Step(rng *rand.Rand, sp Species, p Pair, dt float64) Outcome {
	var o Outcome
	r := CriticalRadius(p.WhaleLength, p.WhaleLength*sp.WidthOverLength)
	o.PEncounter = math.Min(1, EncounterRate(p.VBoat, p.VWhale, r, p.CellArea)*dt)
	if rng.Float64() >= o.PEncounter {
		return o
	}
	o.Encounter = true
	if rng.Float64() >= sp.PropAtStrikeDepth(p.Zone, p.Class) {
		return o
	}
	o.AtDepth = true
	if !sp.Unresponsive[p.Zone] && sp.Avoids(rng, p.VBoat, p.Class, p.BottomDepth) {
		o.Avoided = true
		return o
	}
	o.Collision = true
	o.Lethal = rng.Float64() < sp.PLethalFor(p.VBoat*MsToKnots, p.Class, p.Lethality)
	return o
}
