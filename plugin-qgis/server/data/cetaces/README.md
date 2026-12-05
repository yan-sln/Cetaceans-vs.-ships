# Cétacés : effectifs et habitat

| Fichier | Contenu |
|---|---|
| `densite_<espece>.asc` (+ `.prj`) | Densité attendue (individus/km²) sur la grille de 1 km en UTM 28N, telle que la simulation l'utilise (mois 6). Terre = −9999. S'ouvre dans QGIS |
| `densites_cetaces.png` | Les quatre cartes, avec les isobathes 500, 1000 et 2000 m |

Pour régénérer ces fichiers (pour un autre mois, par exemple) :

```
go run ./cmd/batch -days 0 -csv "" -export-habitat data/cetaces -mois 12
```

Le code est dans `internal/scenario/habitat.go`. Les sources [S#] sont détaillées dans `docs/sources/SOURCES.md`.

## Méthode

Pour chaque espèce, la densité d'une cellule est le produit de quatre termes :

**préférence de profondeur × poids de l'île la plus proche × facteur de distance à la côte × facteur de zone**

Le poids régional (île × zone) est lissé sur environ 15 km pour éviter des frontières nettes entre îles voisines.

Cette carte sert deux fois :
- **au placement initial** : les animaux sont tirés proportionnellement à la densité ;
- **aux déplacements** : un pas vers une cellule moins dense n'est accepté qu'avec la probabilité ρ_nouvelle / ρ_actuelle (règle de Metropolis, `agents.Whale`).

**Effectif total.** Il est calé sur une estimation publiée pour une zone de référence :

N_total = N_ref × (densité totale) / (densité dans la zone de référence)

## Paramètres par espèce

| Espèce | Profondeur préférée | Répartition | Référence de l'effectif | Effectif simulé |
|---|---|---|---|---|
| Cachalot | Croissante de 500 à 1500 m, puis maximale [S26] | Toutes les îles ; présence 3 fois plus faible au-delà de 27 km de l'isobathe 500 m [H] | 224 (IC 120–418) dans 52 933 km² [S26] | **382** |
| Globicéphale tropical | 900–1200 m (moyenne 1077 m) [S35] | Proche des côtes (5,8 km en moyenne) [S35]. SO de Tenerife = 1 ; La Gomera 0,3 [S35] ; reste de Tenerife 0,15 ; îles orientales 0,05 ; La Palma 0,02 ; El Hierro ≈ 0 [H] | 636 au SO de Tenerife (362 résidents à 1 247 avec les transients) [S36] | **1665** |
| Baleine à bec de Cuvier | Pic vers 1000 m, 90 % entre 325 et 1660 m [S38] | Associée aux îles ; El Hierro = 1, autres îles 0,25 [H] | 47 autour d'El Hierro (2018–2019) [S37] | **350** |
| Rorqual de Bryde | Au-delà de 100 m, avec une préférence côtière (décroissance sur 20 km) [S40][S42][H] | Tenerife–La Gomera = 1, Gran Canaria 0,7, autres 0,3 [S41][S40] | 30 en haute saison (catalogue : 51 individus) [S39][H] ; × 0,3 d'octobre à février [S41][H] | **30** (juin), **9** (décembre) |

## Contrôles

**Sorties d'observation.** Les 41 bateaux d'observation du sud-ouest de Tenerife servent de contrôle indépendant : en réalité, presque toutes les sorties voient des cétacés. Le bilan affiché en fin de simulation donne ce taux.
- Avec ces effectifs : **93 %** de sorties réussies, et 2,2 observations par sortie.

**Mortalité (30 jours simulés, graine 1, une seule réalisation)** :

| Scénario | E[morts] cachalot | globicéphale | Bryde | Cuvier | Total |
|---|---|---|---|---|---|
| Juin, sans limite | 1,43 | 1,92 | 1,23 | 0,10 | 4,67 |
| Juin, 13 nœuds dans la zone sensible | 1,39 | 1,40 | 1,03 | 0,10 | 3,90 |
| Décembre, sans limite | 1,43 | 1,92 | 0,19 | 0,10 | 3,63 |

Pour le cachalot, la simulation donne environ 17 morts par an. Aux Canaries, on recense en moyenne 2,3 cachalots échoués par an avec des traces de collision (IMMA, S36), ce qui est un **minimum**, puisque la plupart des carcasses coulent ou dérivent au large. Le modèle surestime donc probablement le risque, d'un facteur à préciser. Les causes à examiner :
- l'hypothèse de rencontre aléatoire dans la cellule de 1 km ;
- l'évitement, qui est le paramètre le plus incertain selon Blondin et al. ;
- le facteur de complétion des flottes.

## Limites

- **Effectifs hors des zones de référence.** Les poids par île sont des hypothèses [H]. Les totaux pour les globicéphales et les Cuvier sont des ordres de grandeur. Le paramètre `-cetaces` (multiplicateur) sert à l'analyse de sensibilité.
- **Profondeurs tronquées.** La grille code « ≥ 2000 m » par 2000 : la préférence du cachalot pour les eaux très profondes n'est pas distinguée au-delà.
- **Animaux simulés un par un.** Les globicéphales vivent en groupes d'environ 16 individus [S35], mais ici chaque individu se déplace indépendamment. Le nombre de rencontres attendu est le même, mais leur variance est sous-estimée.
- **Saisonnalité limitée au rorqual de Bryde.** Les autres espèces sont présentes toute l'année [S26].
