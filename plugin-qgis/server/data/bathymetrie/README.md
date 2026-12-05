# Bathymétrie des Canaries

| Fichier | Contenu | Origine |
|---|---|---|
| `contours_emodnet_canaries.geojson` | Isobathes de 50, 100, 200, 500, 1000 et 2000 m (lon/lat WGS84), découpées à la zone des Canaries | Étape 1, depuis `EMODnet_Bathymetry_2022_contours/` |
| `terre_naturalearth_canaries.geojson` | Trait de côte : 9 polygones (îles et côte africaine) | Natural Earth 10m land, domaine public |
| `profondeur_canaries_1000m.asc` (+ `.prj`) | **Grille lue par le moteur Go** : 555 × 270 cellules de 1 km en UTM 28N (EPSG:32628). Valeurs = profondeur en m (positive), terre = −9999 | Étape 2 |
| `controle_bathymetrie.png` | Carte de contrôle (grille et isobathes, ports) | — |

Emprise : longitude −18,6° -> −13,0°, latitude 27,3° -> 29,7°, soit d'El Hierro à Lanzarote avec une marge.

## Préparation

La grille a été préparée par la découpe des isobathes EMODnet 2022, puis interpolation sur la grille de 1 km avec le trait de côte Natural Earth.

Avec une grille plus fine (500 m par exemple), il faudrait aussi réduire le pas de temps de la simulation. Le moteur vérifie qu'un navire ne parcourt pas plus d'une cellule par pas : à 30 nœuds avec des cellules de 500 m, il faut `-dt` < 32 s (`go run ./cmd/batch -dt 30`).

## Méthode et limites

1. Les sommets des isobathes (profondeur connue) et du trait de côte (0 m) sont projetés en UTM 28N.
2. La profondeur est interpolée linéairement sur une triangulation de Delaunay, au centre de chaque cellule. Hors de l'enveloppe convexe, on prend la valeur du point connu le plus proche.
3. Le masque terre est appliqué : une cellule dont le centre est dans un polygone de terre vaut −9999.

**Limites :**
- **Profondeurs supérieures à 2000 m codées 2000.** Le fichier de contours ne contient pas d'isobathe plus profonde dans la zone, alors que les chenaux et le large dépassent souvent 3000 m. 
- **Trait de côte au kilomètre près.** Natural Earth est une source à l'échelle 1:10 M. Certains ports tombent dans une cellule « terre » : le scénario les recale sur la cellule d'eau la plus proche (500 à 700 m).
- **Pas de ligne 0 m dans les contours EMODnet.** Entre la côte et l'isobathe de 50 m, la profondeur est interpolée.

## Source

- EMODnet Bathymetry Consortium (2022). *EMODnet Digital Bathymetry (DTM 2022)*, isobathes dérivées. Licence CC BY 4.0. https://emodnet.ec.europa.eu/en/bathymetry
- Natural Earth, *10m Physical Vectors – Land*. Domaine public. https://www.naturalearthdata.com
