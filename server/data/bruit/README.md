# Bruit des navires et réaction des cétacés

| Fichier | Contenu |
|---|---|
| `bruit_moyen_juin_30j.asc` (+ `.prj`) | Bruit moyen des navires (dB re 1 µPa, large bande, moyenne des intensités, bruit ambiant compris) sur 30 jours simulés en juin. Échantillonné toutes les heures, grille de 1 km en UTM 28N. S'ouvre dans QGIS |
| `carte_bruit_moyen.png` | La même carte, avec le contour à 120 dB (seuil de dérangement de la NOAA pour un bruit continu) |

Le code est dans `internal/env/noise.go` (sources et propagation) et `internal/agents/whale.go` (réaction). Les sources [S43]–[S52] sont détaillées dans `docs/sources/SOURCES.md`.

```
go run ./cmd/batch -export-bruit data/bruit/bruit_moyen.asc   # carte du bruit
go run ./cmd/batch -bruit=false                                   # exposition calculée, sans réaction
```

## Modèle

**Niveau source d'un navire** (dB re 1 µPa @ 1 m) :

SL = SL_type + écart propre au navire + 15,39 · log10(v / v_réf)

- **SL_type et v_réf** : moyennes par classe de 1 582 passages mesurés (Veirs et al. 2016) [S43]. Valeurs : cargo 175, pétrolier 174, passagers 166, pêche 164, autre 163, petits bateaux 159.
- **Bateaux d'observation** : 150 dB à 6 nœuds, mesurés à Tenerife (140 dB en électrique à 160 dB pour un grand catamaran) [S44].
- **Écart propre** : tiré une fois par navire (écart-type de 4 à 9 dB selon la classe) [S43].
- **Vitesse** : +15,39 dB par décade [S45]. Ralentir de 20 à 13 nœuds retire environ 3 dB.
- **Navire arrêté** : il n'émet rien.

**Propagation.** Perte de 18,6 · log10(r), mesurée par Veirs et al. [S43]. L'absorption est négligée.

**Ombre à l'étrave.** La coque masque l'hélice vers l'avant, si bien qu'un navire s'entend mal devant lui [S46]. C'est modélisé par −12 dB sur ±30° autour du cap [H].

**Niveau reçu.** Somme des intensités de tous les navires audibles, plus un bruit ambiant de 95 dB [H].

**Réaction.** Chaque cétacé tire à la naissance son propre seuil, selon une loi normale propre à l'espèce. Au-dessus de ce seuil, il fuit :
- cap opposé aux navires, chaque navire pondéré par son intensité ;
- vitesse de fuite ;
- préférence d'habitat ignorée pendant au moins une durée minimale.

Pas de réaction dans les états « sans réaction » : repos du cachalot [S10] et repos nocturne du rorqual de Bryde [S25].

| Espèce | Seuil moyen ± écart-type | Fuite | Justification |
|---|---|---|---|
| Baleine à bec de Cuvier | 122 ± 6 dB | 2 m/s, au moins 1 h | Espèce la plus sensible : seuils d'évitement de 117 à 126 dB [S47] ; effet d'un navire à 5,2 km, soit 135 dB reçus [S48] ; alimentation réduite de moitié par un navire bruyant [S51] |
| Globicéphale tropical | 120 ± 6 dB | 1,5 m/s, au moins 15 min | À Tenerife, un moteur à essence à 60 m réduit le repos et l'allaitement, un moteur électrique non [S44] |
| Cachalot | 140 ± 10 dB | 1,5 m/s, au moins 30 min | Réactions faibles aux bateaux [S49] ; pas de changement d'alimentation lors d'une approche de navire sans sonar [S50] |
| Rorqual de Bryde | 150 ± 10 dB | 1,5 m/s, au moins 10 min | Les rorquals plongent devant les navires mais ne les évitent pas latéralement [S52]. La plongée est déjà dans P_avoid |

## Résultats (30 jours en juin, graine 1, une seule réalisation)

**Morts attendues E[morts], sans puis avec fuite :**

| Espèce | Sans fuite | Avec fuite | Écart |
|---|---|---|---|
| Globicéphale | 1,92 | 1,22 | −36 % |
| Cuvier | 0,114 | 0,065 | −43 % |
| Cachalot | 1,41 | 1,44 | ≈ 0 |
| Rorqual de Bryde | 1,80 | 2,02 | ≈ 0 (fluctuation) |
| **Total** | **5,24** | **4,74** | **−10 %** |

**Avec la limite de 13 nœuds dans la zone sensible :**

| Scénario | Sans fuite | Avec fuite |
|---|---|---|
| Sans limite | 5,24 | 4,74 |
| 13 nœuds | 4,71 | 4,18 |

**Exposition et fuites (avec réaction) :**

| Espèce | Individus·h ≥ 120 dB (sans -> avec fuite) | Individus·h en fuite | Fuites déclenchées |
|---|---|---|---|
| Globicéphale | 2 731 -> 1 604 | 10 974 | 33 329 |
| Cuvier | 296 -> 149 | 2 120 | 1 968 |
| Cachalot | 309 -> 295 | 283 | 533 |
| Rorqual de Bryde | 39 -> 44 | 0,5 | 3 |

**Lecture des résultats :**
- **La fuite protège les espèces sensibles** (globicéphale, Cuvier) en les éloignant des couloirs. Elle ne change rien pour celles qui réagissent peu (cachalot, Bryde), qui portent l'essentiel du risque restant.
- **Ce n'est pas gratuit.** Chaque globicéphale fuit une vingtaine de fois par mois, et chaque Cuvier environ 6 fois avec au moins 1 h de pause d'alimentation à chaque fois. C'est le coût énergétique décrit par la littérature [S44][S51].
- **La limite de vitesse et la fuite s'additionnent** (−20 % ensemble). Un navire plus lent est un peu moins bruyant, donc entendu plus tard, mais l'effet de la vitesse sur l'évitement et la létalité l'emporte.
- **L'écart sur le Bryde (+12 %) est du bruit statistique.** Il n'a fui que 3 fois, mais les trajectoires des autres animaux divergent. Il faudra plusieurs graines pour séparer les effets de moins de 15 %.

## Limites

- **Niveaux en large bande, sans pondération auditive.** Les seuils de sensibilité par fréquence (basses, moyennes, hautes fréquences) ne sont pas appliqués, alors que les odontocètes entendent mal les basses fréquences des cargos.
- **Propagation simplifiée.** Ni bathymétrie, ni couche de surface, ni effet de la profondeur de l'animal : un Cuvier à 1000 m ne reçoit pas le même niveau qu'en surface.
- **Pas d'habituation ni d'effet cumulé.** Un animal réagit toujours de la même façon, quel que soit le nombre d'expositions passées.
- **Seuils fondés sur peu d'études**, souvent conduites sur d'autres espèces, ou avec un sonar plutôt qu'un navire. Les hypothèses sont à faire varier.
