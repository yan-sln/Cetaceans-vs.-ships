package collision

// Paramètres des quatre espèces de cétacés qu'on simule aux Canaries.
// Les [S#] renvoient aux sources et les [H] aux hypothèses : voir docs/sources/SOURCES.md.

// On a choisi ces espèces d'après les échouages dus à des collisions aux
// Canaries [S2][S3] : cachalot, baleine à bec de Cuvier, globicéphale tropical
// et rorqual de Bryde.

// Rapport longueur / diamètre d'environ 4,5 pour toutes [S5],
// donc largeur = hauteur = L / 4,5.
const finenessRatio = 4.5

// Forme de la Weibull pour la vitesse de nage : on garde celle de l'article
// (k = 1,48, baleine franche) car on n'a rien par espèce [S1][H]. On adapte
// juste la moyenne.
const swimSpeedShape = 1.48

// Distance de réaction : pas de données par espèce, on garde celles de l'article [S1][H].
const reactMin, reactMax = 10.0, 1200.0

func kmhToMs(v float64) float64 { return v / 3.6 }

// SpermWhale : cachalot (Physeter macrocephalus). C'est l'espèce la plus
// touchée aux Canaries, 24 cas sur 59 entre 1991 et 2007 [S2].
func SpermWhale() Species {
	L := 10.7 // femelle adulte, jusqu'à 10,7 m [S6]. Les groupes sont des femelles et des jeunes (mâles : 15,8 m)
	return Species{
		Name:       "Physeter macrocephalus",
		LengthMean: L, LengthSD: 2.5, // SD [H], assez large pour aller des jeunes (44 % des cas [S2]) aux mâles
		WidthOverLength: 1 / finenessRatio, Height: L / finenessRatio, // [S5][H]
		SpeedShape: swimSpeedShape,
		SpeedScale: WeibullScaleForMean(kmhToMs(3.7), swimSpeedShape), // en alimentation, environ 2 nœuds soit 3,7 km/h [S8]
		DescentMin: 1.45 - 2*0.19, DescentMax: 1.45 + 2*0.19,          // 1,45 m/s +/- 0,19 [S9], on prend moyenne +/- 2 SD [H]
		ReactDistMin: reactMin, ReactDistMax: reactMax,
		PropAbove5: map[string]float64{
			"alimentation":  9.0 / (45 + 9), // 45 min de plongée puis 9 min en surface [S7]
			"repos":         0.5,            // en drift-dive, soit tête en surface soit vers 10 m [S10], on met la moitié [H]
			"socialisation": 0.7,            // [H] à calibrer
		},
		PropAbove15: map[string]float64{
			"alimentation":  9.0 / (45 + 9), // [S7]
			"repos":         1.0,            // drift-dives juste sous la surface, vers 10 m [S10][S9]
			"socialisation": 0.9,            // [H]
		},
		StateBudget: map[string]float64{
			"alimentation":  0.72,             // plus de 72 % du temps à s'alimenter [S7]
			"repos":         0.071,            // 7,1 % du temps en drift-dive [S10]
			"socialisation": 1 - 0.72 - 0.071, // le reste [H]
		},
		Unresponsive: map[string]bool{"repos": true}, // en drift-dive le groupe ne réagit pas au navire [S10]
		// Bruit : peu de réaction aux bateaux d'observation [S49] et pas d'arrêt de
		// l'alimentation quand un navire sans sonar approche [S50], donc seuil haut [H].
		// Pas de réaction au repos [S10].
		NoiseThresholdMean: 140, NoiseThresholdSD: 10, FleeSpeed: 1.5, FleeMin: 1800, // [S49][S50][H]
	}
}

// CuvierBeakedWhale : baleine à bec de Cuvier (Ziphius cavirostris).
// 7 cas sur 59 aux Canaries (12 %) [S2].
func CuvierBeakedWhale() Species {
	L := 5.8 // 4,6 à 7,0 m, pas de différence mâle/femelle, on prend le milieu [S17]
	return Species{
		Name: "Ziphius cavirostris",
		// Le GLM de létalité a été fait sur des grandes baleines, il ne marche pas
		// vraiment pour un animal de 4 à 6 m : on encadre la létalité [S4][H].
		LethalityOutOfDomain: true,
		LengthMean:           L, LengthSD: 0.6, // SD environ étendue / 4 [H]
		WidthOverLength: 1 / finenessRatio, Height: L / finenessRatio, // [S5][H]
		SpeedShape: swimSpeedShape,
		SpeedScale: WeibullScaleForMean(kmhToMs(2.41), swimSpeedShape), // proxy : baleine à bec de Blainville, 2,41 km/h [S18][H]
		DescentMin: 1.3, DescentMax: 1.7,                               // plongées profondes, 1,5 m/s (entre 1,3 et 1,7) [S19]
		ReactDistMin: reactMin, ReactDistMax: reactMax,
		// On a seulement le temps au-dessus de 50 m, donc c'est un maximum pour 5 m et 15 m [S20][S21]
		PropAbove5:  map[string]float64{"jour": 0.12, "nuit": 0.25}, // [S20]
		PropAbove15: map[string]float64{"jour": 0.12, "nuit": 0.25}, // [S20]
		StateBudget: map[string]float64{"jour": 0.5, "nuit": 0.5},   // [H] 12 h de jour, 12 h de nuit
		// Bruit : c'est l'espèce la plus sensible. La baleine à bec commune évite
		// les navires dès 117-126 dB [S47], la Blainville réagit à un navire jusqu'à
		// 5,2 km (environ 135 dB) [S48] et le bruit d'un navire fait baisser
		// l'alimentation du Cuvier [S51]. Elle fuit vite et arrête longtemps de
		// s'alimenter [S51].
		NoiseThresholdMean: 122, NoiseThresholdSD: 6, FleeSpeed: 2.0, FleeMin: 3600, // [S47][S48][S51][H]
	}
}

// ShortFinnedPilotWhale : globicéphale tropical (Globicephala macrorhynchus).
// Population résidente au sud-ouest de Tenerife ; 6 cas sur 59 [S2].
func ShortFinnedPilotWhale() Species {
	// Femelles 3,7 m, mâles 5,5 m [S11], un mâle adulte pour 8 femelles [S12]
	L := (8*3.7 + 5.5) / 9 // environ 3,9 m
	return Species{
		Name: "Globicephala macrorhynchus",
		// Même chose que pour le Cuvier : le GLM n'est pas fait pour un animal
		// de 4 à 6 m, on encadre la létalité [S4][H].
		LethalityOutOfDomain: true,
		LengthMean:           L, LengthSD: 0.7, // [H]
		WidthOverLength: 1 / finenessRatio, Height: L / finenessRatio, // [S5][H]
		SpeedShape: swimSpeedShape,
		SpeedScale: WeibullScaleForMean(kmhToMs(3.4), swimSpeedShape), // 3,4 km/h, golfe du Mexique [S13]
		DescentMin: 2.0 - 2*0.2, DescentMax: 2.0 + 2*0.2,              // 2 m/s +/- 0,2 au large de Tenerife [S14], on prend +/- 2 SD [H]
		ReactDistMin: reactMin, ReactDistMax: reactMax,
		// 76,3 % du temps en surface (pas en plongée sous 10 m), de jour, à Madère [S15]
		PropAbove5:  map[string]float64{"jour": 0.763, "nuit": 0.763}, // on suppose pareil la nuit [H]
		PropAbove15: map[string]float64{"jour": 0.763, "nuit": 0.763}, // en vrai le seuil est à 10 m [S15]
		StateBudget: map[string]float64{"jour": 0.5, "nuit": 0.5},     // [H]
		// Bruit : un bateau d'observation (~150 dB à 60 m, donc ~117 dB reçus) réduit
		// le repos et l'allaitement, un bateau électrique (~107 dB reçus) ne change
		// rien [S44]. La gêne commence donc vers 110-117 dB ; pour la fuite on met
		// un seuil un peu plus haut [H].
		NoiseThresholdMean: 120, NoiseThresholdSD: 6, FleeSpeed: 1.5, FleeMin: 900, // [S44][H]
	}
}

// BrydesWhale : rorqual de Bryde (Balaenoptera edeni/brydei).
// 2 cas entre 1991 et 2007 [S2], 3 entre 1999 et 2022 [S3].
func BrydesWhale() Species {
	L := 12.8 // moyenne de 14 animaux morts (8,6 à 15,4 m) dans le golfe d'Hauraki [S22]
	return Species{
		Name:       "Balaenoptera edeni",
		LengthMean: L, LengthSD: 1.7, // SD environ étendue / 4 [H]
		WidthOverLength: 1 / finenessRatio, Height: L / finenessRatio, // [S5][H]
		SpeedShape: swimSpeedShape,
		SpeedScale: WeibullScaleForMean(kmhToMs(5.33), swimSpeedShape), // 5,33 km/h, un seul animal suivi par satellite [S23]
		DescentMin: 0.9, DescentMax: 2.0,                               // proxy : rorqual de Rice (espèce proche), 0,9 à 2,0 m/s [S24][H]
		ReactDistMin: reactMin, ReactDistMax: reactMax,
		// 73 % du temps au-dessus de 8,5 m et 91 % au-dessus de 14 m (jour et nuit) [S22]
		PropAbove5:   map[string]float64{"actif": 0.73, "repos_nuit": 0.73},
		PropAbove15:  map[string]float64{"actif": 0.91, "repos_nuit": 0.91},
		StateBudget:  map[string]float64{"actif": 0.5, "repos_nuit": 0.5}, // il ne se repose que la nuit [S25] ; 50/50 [H]
		Unresponsive: map[string]bool{"repos_nuit": true},                 // moins vigilant au repos [S25], donc pas d'évitement [H]
		// Bruit : les rorquals évitent mal les navires. Le rorqual bleu plonge dans
		// 55 % des passages mais ne s'écarte pas sur le côté [S52]. La plongée est
		// déjà comptée dans P_avoid, donc la fuite horizontale est rare [H].
		NoiseThresholdMean: 150, NoiseThresholdSD: 10, FleeSpeed: 1.5, FleeMin: 600, // [S52][H]
	}
}

// CanarySpecies renvoie les quatre espèces, indexées par nom court.
func CanarySpecies() map[string]Species {
	return map[string]Species{
		"cachalot":      SpermWhale(),
		"ziphius":       CuvierBeakedWhale(),
		"globicephale":  ShortFinnedPilotWhale(),
		"rorqual_bryde": BrydesWhale(),
	}
}
