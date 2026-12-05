# Trafic maritime des Canaries : densités, routes et débits par type

| Fichier | Contenu |
|---|---|
| `densite_<type>_2022_2025.asc` (+ `.prj`) | Densité de routes moyenne 2022–2025 (passages par an et par cellule), reprojetée sur la grille de 1 km en UTM 28N. Terre = −9999. S'ouvre dans QGIS |
| `routes.geojson` | **Routes lues par le moteur Go** : 147 lignes (lon/lat WGS84). Propriétés : `type`, `origine`, `destination`, leur nature (`port`, `bord`, `zone`), `trajets_an`, `longueur_km`, `source` (`horaires` ou `ajustement`) et `facteur_completion` |
| `horaires_ferries.csv` | **Entrée** : traversées par semaine et par sens des lignes de ferry, avec la compagnie et l'URL de la source |
| `bilan_couverture.csv` | Part du trafic de la carte reproduite par les routes, par type, et facteur de complétion |
| `controle_horaires.csv` | Pour chaque ligne de ferry : débit des horaires et débit vu par les cartes « passager » et « autre » |
| `apercu_routes.png` | Routes sur le fond de densité, par type ; l'épaisseur suit le débit |

Types (catégories AIS d'EMSA) : `cargo` (AIS 70–79), `petrolier` (80–89), `passager` (60–69 : ferries et croisières), `peche` (30), `autre` (tout le reste : remorqueurs, pilotes, plaisance équipée d'AIS, **ferries rapides** AIS 40–49…).

Le moteur ajoute deux types absents des cartes AIS : `observation` (bateaux d'observation des cétacés) et `petit` (petits bateaux sans AIS). Voir plus bas.

## Préparation

Les routes et leurs débits ont été calculés à partir des cartes annuelles EMODnet/EMSA, de la grille de profondeur et de `horaires_ferries.csv`.


## Méthode

Pour chaque type de navire :

1. **Densité moyenne 2022–2025** sur la grille de la simulation (2020 est exclue à cause du Covid).
2. **Terminaux.**
   - **Ports nommés** de la liste `PORTS`, recalés sur la cellule la plus fréquentée à moins de 4 km (1,5 km pour les ports des lignes de ferry).
   - **Ports détectés** automatiquement : maxima de densité le long des côtes.
   - **Bords** : points où le trafic entre ou sort de la zone d'étude (transit).
   - **Zones** au large, pour la pêche et le type « autre ».
3. **Routes candidates** : plus court chemin (Dijkstra) entre chaque paire de terminaux, en mer et sans couper les coins de terre. Une cellule coûte d'autant moins qu'elle est fréquentée, donc les chemins suivent les couloirs réels.
4. **Débits ajustés (moindres carrés non négatifs).** On cherche les trajets par an x ≥ 0 de chaque route pour que, dans chaque bloc de 10 km × 10 km, les km·trajets des routes égalent ceux de la carte. L'ajustement se fait par blocs et non par cellule parce que le trafic réel s'étale sur plusieurs kilomètres autour des axes : pour le cargo, la moitié du trafic couvre environ 10 000 km².
5. **Ferries calés sur les horaires.** Pour le type `passager`, les lignes de `horaires_ferries.csv` reçoivent un débit **imposé** (2 sens × traversées par semaine × 52). Les autres routes passagers expliquent le reste de la carte.
6. **Ferries rapides.** EMSA classe les navires à grande vitesse (AIS 40–49) en « autre ». Sur la ligne Los Cristianos–La Gomera, la carte « autre » compte 3 fois plus de passages que la carte « passager ». Pour le type `autre`, les lignes de ferry sont donc ajoutées comme **routes fantômes** : elles absorbent ce trafic puis ne sont pas exportées, puisque les horaires le comptent déjà.
7. **Sélection** des routes qui portent 97 % des km·trajets (au plus 60 par type), réajustement, puis simplification (Douglas–Peucker, 500 m) sans traverser la terre.

## Résultats (`bilan_couverture.csv`)

| Type | Routes | Part du trafic reproduite | km·trajets des routes / carte | Facteur de complétion |
|---|---|---|---|---|
| cargo | 33 | 55 % | 61 % | 1,65 |
| petrolier | 29 | 45 % | 51 % | 1,96 |
| passager | 11 | 62 % | 109 % (horaires) | 1 |
| peche | 60 | 47 % | 51 % | 1,95 |
| autre | 14 | 66 % | 26 % + 44 % de ferries rapides | 2,16 |

La version précédente (routes de densité médiane, sans ajustement) ne portait que 7 à 26 % des km·trajets selon le type.

Le **facteur de complétion** vaut (km·trajets de la carte − ferries rapides) / km·trajets des routes, plafonné à 3. Le trafic diffus que les routes ne portent pas est ainsi reporté sur elles au prorata. Le moteur l'applique par défaut (`-completer=false` pour le désactiver). Il change la taille des flottes, pas la répartition entre routes.

**Contrôle des horaires (`controle_horaires.csv`)** : une fois les cartes « passager » et « autre » additionnées, les horaires valent 1,2 à 2,4 fois le trafic vu par la carte. L'écart est cohérent avec les trous de couverture AIS, et les horaires relevés correspondent aux périodes les plus chargées. Las Palmas–Puerto del Rosario sort à 0,5 parce que son couloir se confond avec celui de Morro Jable.

**Ligne ignorée :** Órzola–La Graciosa (116 traversées par semaine). Le détroit d'El Río fait environ 1 km de large et il est fermé sur la grille de 1 km : le chemin ferait 25 km au lieu de 5. C'est une ligne courte en eaux peu profondes, hors de l'habitat des espèces simulées.

## Navires sans AIS ajoutés par le moteur

- **`observation`** : 41 bateaux sous licence dans le sud-ouest de Tenerife (2018), répartis entre Puerto Colón, Los Cristianos, Los Gigantes et Las Galletas. On peut en ajouter environ 70 sans licence (estimation associative) avec `-observation-illegaux 70`. Comportement : sorties de 2 à 3 h vers 10 h, 12 h 30 et 15 h 30 ; recherche au large ; approche d'un cétacé repéré en surface ; observation à environ 100 m pendant 30 min au plus, à 4 nœuds au plus dans les 300 m, jamais à moins de 60 m (Decreto 178/2000, RD 1727/2007) ; retour au port. Sources S29–S32 dans `docs/sources/SOURCES.md` (à la racine du dépôt).
- **`petit`** : petits bateaux de moins de 12 m (pêche artisanale, plaisance). Ils suivent les routes de pêche mais restent près de la côte. L'AIS n'est obligatoire qu'au-delà de 15 m pour la pêche. Leur nombre vaut (facteur − 1) × la flotte de pêche, avec un facteur de 3,5 par défaut d'après Blondin et al. (2025) (`-petits 1` pour les retirer).

## Limites

- **Les profils des navires sont des hypothèses** (longueur, vitesse, temps à quai, durée de pêche) : voir `agents.Profiles` et `agents.Observation`.
- **La complétion concentre le trafic diffus sur les routes.** Le total de km·trajets est juste, mais sa répartition dans l'espace est plus resserrée que dans la réalité.
- **Les bateaux d'observation AIS** (catamarans) sont peut-être déjà en partie dans la carte « autre ». La complétion du type `autre` et l'agent `observation` peuvent alors compter une partie de ce trafic deux fois.
- **Les ports restent en position approchée**, recalés automatiquement sur la densité.

## Source
EMODnet Human Activities, *EMSA Route Density Maps* (2022–2025), produites par l'Agence européenne pour la sécurité maritime (EMSA). https://emodnet.ec.europa.eu/en/human-activities
