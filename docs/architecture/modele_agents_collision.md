# Modèle des agents : collisions navires–cétacés (îles Canaries)

Ce modèle reprend le modèle de risque de rencontre de **Blondin et al. (2025, *Scientific Reports* 15:736)**. Les formules et les paramètres viennent du **code R publié par les auteurs** (`github.com/SEFSC/VesselStrikeRiskModel`, `Step1_RiskModel.R`), parce que dans l'article les équations sont des images. La létalité vient de **Garrison et al. (2025, *Front. Mar. Sci.* 11:1467387)**, avec les coefficients exacts tirés du fichier `LethalityCurveGLM_26Apr24.RDS`.

Implémentation Go : `server/internal/collision/collision.go` (avec tests).

---

## 1. La formule, une étape après l'autre

Pour **un navire** et **un cétacé** dans la **même cellule** pendant Δt, on a cinq tirages successifs :

```
RENCONTRE  ──►  DANS LA TRANCHE D'EAU  ──►  PAS D'ÉVITEMENT  ──►  COLLISION  ──►  LÉTALE ?
  λ·Δt             P_surface                  1 − P_avoid                       P_lethal
```

Article (Éq. 1) : `M = Σ_tracks Σ_cells Σ_months  λ·t · P_surface · (1 − P_avoid) · P_lethal · N_w`

### 1.1 Taux de rencontre λ (Martin et al. 2016, modèle 2D)

On suppose que le navire et le cétacé se déplacent de façon aléatoire dans une cellule d'aire *S*.

```
λ = (2·r / S) · √(v_w² + v_b²) · J(α)
α = 2·v_w·v_b / (v_w² + v_b²)
J(α) = (1/2π) ∫₀^{2π} √(1 − α·cos θ) dθ
```

| Symbole | Sens | Valeur dans l'article |
|---|---|---|
| r | rayon critique = √(L·W/π) du **cétacé** (le rayon du navire est calculé mais pas utilisé) | L ~ N(13,5 ; 0,61) m, W = L·3,5/14,5 -> r ≈ 3,7 m |
| v_w | vitesse de nage | Weibull(k = 1,48 ; λ = 0,43 m/s), moyenne ≈ 0,39 m/s |
| v_b | vitesse du navire (AIS) | m/s |
| S | aire de la cellule | 10 × 10 km = 10⁸ m² |
| t | temps de traversée de la cellule par le navire | s |

> **Conséquence importante :** comme v_b ≫ v_w, λ·t ≈ 2·r·d / S, où *d* est la distance parcourue dans la cellule. **Le nombre de rencontres par km ne dépend presque pas de la vitesse** (vérifié : 7,5·10⁻⁴ rencontre pour 10 km avec 1 cétacé dans la cellule, de 8 à 30 nœuds). Ralentir agit sur **l'évitement** et sur **la létalité**. Dévier la route agit sur **les rencontres**. Les deux mesures jouent donc sur des termes différents, et leurs effets se **multiplient**. C'est ce qui permet de tester l'hypothèse principale du projet.

### 1.2 Présence dans la tranche d'eau du navire, P_surface

On fait un tirage de Bernoulli avec p = proportion du temps passée au-dessus du tirant d'eau. Les données viennent de 146 balises de plongée, par région comportementale.

| Classe de navire | Tirant d'eau | Couche utilisée |
|---|---|---|
| S, M, L (< 350 ft) | 5 m | % du temps au-dessus de 5 m |
| XL (≥ 350 ft) | 15 m | % du temps au-dessus de 15 m |

Valeurs pour la baleine franche (dessus de 5 m / dessus de 15 m) : Southeast 56,4 % / 93,0 % ; Cape Cod Bay 91,0 % / 95,3 % ; Mid-Atlantic 87,6 % / 96,9 % ; Northeast 39,2 % / 58,7 %.

### 1.3 Évitement vertical, P_avoid (Éq. 2–4)

```
z_atteinte = z₀ + v_descente · (d_réaction / v_b)

z₀            ~ U(0, tirant d'eau)
v_descente    ~ U(0,81 ; 2,0) m/s
d_réaction    ~ U(10 ; 1200) m
zone_frappe   = tirant d'eau × facteur hélice   (×1 si S/M/L -> 5 m ; ×2 si XL -> 30 m)
hauteur       = 3 m

Évitement  ⇔  fond > zone_frappe + hauteur   ET   z_atteinte > zone_frappe
```

Note : le texte de l'article compare *z* à « zone + hauteur », alors que le code compare *z* à la zone seule. L'implémentation Go suit le code. Les cellules dont le fond fait moins de 3 m sont exclues.

### 1.4 Létalité, P_lethal (GLM logistique, Garrison et al. 2025)

Le modèle final publié est retenu (tableau 3 de l'article) : ~ vitesse + classe + bosse + vitesse × bosse. « Létal » regroupe les blessures graves et les morts.

```
logit(p) = −1,744 + 0,129·v_nœuds + β_classe + [bosse] · (−0,139 − 0,103·v_nœuds)
β_S = 0   β_M = 0,113   β_L = 0,617   β_XL = 2,498
```

| Nœuds | S | M | L | XL |
|---|---|---|---|---|
| 10 | 0,39 | 0,42 | 0,54 | 0,89 |
| 15 | 0,55 | 0,58 | 0,69 | 0,94 |
| 20 | 0,70 | 0,72 | 0,81 | 0,97 |
| 25 | 0,81 | 0,83 | 0,89 | 0,98 |

À 10 nœuds, on retrouve exactement le tableau 4 de l'article (0,389 ; 0,416 ; 0,541 ; 0,886).

Correction du 26/11/2026 : le code utilisait jusque-là une version antérieure du modèle, trouvée dans le dépôt de Blondin et al. (`LethalityCurveGLM_26Apr24.RDS` : −1,8159 ; 0,13787 ; M 0,5961 ; L 0,5158 ; XL 2,5622). Elle surestimait d'environ 25 % la létalité des navires de 12 à 20 m, et donnait la classe M plus létale que la L.

Classes : S < 12,19 m ; M de 12,19 à 19,81 m ; L de 19,81 à 106,68 m ; XL ≥ 106,68 m. L'article ne modélise pas les navires de moins de 26 ft (7,9 m).

**Globicéphale et baleine à bec de Cuvier : létalité encadrée.** Le GLM a été ajusté sur des grandes baleines (dont 4 cachalots) ; pour des animaux de 4 à 6 m, il est hors de son domaine. Le moteur calcule donc deux espérances à chaque pas :
- **hypothèse basse** : le GLM tel quel ;
- **hypothèse haute** : toute collision avec un navire L ou XL (≥ 19,8 m) est mortelle, et S/M gardent le GLM [H].

L'option `-letalite-odontocetes basse|haute` (défaut : basse) choisit celle qui sert aux tirages et à la colonne E[morts]. L'affichage et le CSV donnent toujours les deux (`_exp_morts_basse`, `_exp_morts_haute`). Sur un jour simulé, l'écart reste faible (+5 % pour le globicéphale), car l'essentiel des collisions vient de cargos et de ferries XL, déjà mortelles à près de 90 % selon le GLM. Remplacer cette fourchette par une courbe par espèce (modèle physique `whalestrike`, Kelley et al. 2021) reste à faire.

### 1.5 Ordres de grandeur (sortie de `go test -v`)

| Nœuds | P(évitement), L | P(évitement), XL | P(mort), L | P(mort), XL |
|---|---|---|---|---|
| 10 | 1,00 | 0,93 | 0,54 | 0,89 |
| 15 | 0,99 | 0,90 | 0,69 | 0,94 |
| 20 | 0,99 | 0,86 | 0,81 | 0,97 |
| 30 | 0,98 | 0,79 | 0,94 | 0,99 |

Avec ces paramètres, l'évitement est presque toujours réussi pour les navires de moins de 350 ft. La plupart des morts viennent des grands navires (XL). L'article trouve la même chose : 78 % du risque vient des XL. Dans leur analyse de sensibilité, **la fonction d'évitement est la principale source d'incertitude**. Il faut donc en faire un paramètre réglable dans QGIS.

---

## 2. Les agents

### 2.1 Agent **Navire**

| Attribut | Rôle dans la formule |
|---|---|
| `ID`, `Type` (ferry, fast ferry, cargo, plaisance…) | regroupements pour les indicateurs |
| `Length` -> `Class` (S/M/L/XL) | tirant d'eau, zone de frappe, β_classe |
| `Speed` (m/s), `CruiseSpeed`, `MaxSpeedInZone` | v_b dans λ, P_avoid et P_lethal |
| `Route` (liste de waypoints), `RouteAlt` | trajectoire suivie ; distance *d* par cellule |
| `Pos`, `Heading`, `CurrentCell` | appariement avec les cétacés de la cellule |
| `DistanceTravelled`, `TripTime`, `Delay` | indicateurs de coût pour le trafic |

**Comportement à chaque tick :**
1. Lire la stratégie active pour la cellule courante (`Environment.Policy(cell, class)`).
2. **Vitesse** : `Speed = min(CruiseSpeed, limite de la zone réglementée)` pour le type du navire : 10 nœuds dans la réserve intégrale de La Palma, ou la limite du scénario `-limite-zmpv` dans la zone maritime particulièrement vulnérable (scénarios 2 et 4). L'article simule 9,5 à 10 nœuds pour tous les navires qui dépassent 10 nœuds.
3. **Route** : si un cétacé a été signalé ou si la densité du prochain segment dépasse un seuil (scénarios 3 et 4), prendre `RouteAlt` ou recalculer un détour (A* sur la grille, avec un coût = distance + w·densité).
4. Avancer de `Speed·Δt` le long de la route, puis mettre à jour `CurrentCell`, `DistanceTravelled` et `TripTime`.

Le navire **ne détecte pas** le cétacé dans le modèle de l'article. Une détection à bord (veille, caméra thermique) pourrait s'ajouter comme une probabilité supplémentaire : « le navire détecte et évite ». Les auteurs le suggèrent dans leur discussion.

### 2.2 Agent **Cétacé**

| Attribut | Rôle dans la formule |
|---|---|
| `Species` (paramètres, cf. § 3) | toutes les distributions |
| `Length` ~ N(μ, σ) tiré à la naissance | rayon critique *r* |
| `SwimSpeed` ~ Weibull(k, λ) retiré à chaque tick ou chaque N ticks | v_w dans λ |
| `BehaviorState` (repos, alimentation, transit, socialisation) | choix de la table P_surface |
| `Pos`, `CurrentCell` | appariement |
| `Alive` | indicateur |

**Comportement à chaque tick :**
1. **Déplacement horizontal** : marche aléatoire corrélée, biaisée vers les cellules de forte densité de la carte de répartition (gradient ou tirage pondéré entre voisins). L'article place les cétacés au hasard dans les cellules, avec une probabilité proportionnelle à la densité, et les y laisse un mois entier. Notre modèle multi-agents les fait bouger, c'est un apport.
2. **Changement d'état comportemental** (chaîne de Markov simple) : il modifie P_surface.
3. La plongée verticale **n'est pas simulée en continu**. Elle est tirée seulement au moment d'une rencontre (P_surface, puis P_avoid). C'est plus fidèle à l'article et cela coûte beaucoup moins de calcul.

### 2.3 Agent / objet **Environnement** (grille)

| Attribut par cellule | Rôle |
|---|---|
| `Area` S | λ |
| `BottomDepth` (bathymétrie EMODnet/GEBCO) | condition d'évitement |
| `Density` (cétacés/km², par mois et par espèce) | biais de déplacement des cétacés ; carte QGIS |
| `BehaviorZone` | sélection de P_surface |
| `IsSensitive` (ZEC/ZSC, corridor) | déclenche la réduction de vitesse |
| `Counters` : rencontres, collisions, morts (tirées et espérées) | carte de risque |

C'est aussi l'environnement qui **apparie** les navires et les cétacés : il garde un index `cell -> []navires` et `cell -> []cétacés`, mis à jour à chaque tick.

### 2.4 (Optionnel) Agent **Régulateur / Stratégie**

Il porte le scénario actif (référence, vitesse, route, combinaison), les paramètres de chaque scénario (vitesse maximale, seuil de densité, liste des zones) et éventuellement des règles dynamiques, par exemple « fermer une zone 24 h après un signalement ». En faire un agent permet de changer de stratégie en cours de simulation depuis le plugin QGIS.

---

## 3. Boucle de simulation (un tick de durée Δt)

```
pour chaque navire b :       b.Decide(policy) ; b.Move(Δt)
pour chaque cétacé w :       w.Move(Δt, densité) ; w.UpdateBehavior()
env.RebuildIndex()

pour chaque cellule c :
  pour chaque navire b dans c, pour chaque cétacé w vivant dans c :
     pEnc = λ(b.Speed, w.SwimSpeed, r(w), c.Area) · Δt
     ── espérance (indicateurs lissés, collision.Expect) ──
     E_enc  += pEnc
     E_coll += pEnc · P_surface · (1 − P̄_avoid(b.Speed, b.Class, c.Depth))
     E_mort += E_coll_local · P_lethal(b.Speed, b.Class)
     ── tirage (événements visibles) ──
     o = collision.Step(rng, species, pair, Δt)
     si o.Collision : émettre l'événement WebSocket (étoile rouge)
     si o.Lethal    : w.Alive = false ; compteur des morts++
```

**Choix de Δt** : λ vaut environ 10⁻⁷ par seconde, donc λ·Δt ≪ 1 même avec Δt = 60 s. Le tirage de Bernoulli est alors une bonne approximation de la loi de Poisson. Il faut seulement que Δt soit assez petit pour qu'un navire ne saute pas une cellule entière en un tick : Δt < taille de cellule / v_max.

### Pourquoi deux comptabilités (tirage et espérance)

Les collisions sont des **événements rares**. Leur nombre suit une loi de Poisson. Une simulation d'un an peut afficher 0 ou 1 collision : les scénarios seraient alors impossibles à comparer. Il faut donc :
- **cumuler l'espérance** (la somme des probabilités) pour les indicateurs « Risque de collision » et « Mortalité estimée ». La variance est faible, et les comparaisons entre scénarios restent stables ;
- **garder les tirages** pour la visualisation (étoiles rouges) et pour le compteur « Nombre de collisions simulées » ;
- **répéter** chaque scénario (l'article fait 1000 répétitions bootstrap) et rapporter la moyenne et l'écart-type. Pour comparer les scénarios proprement, on garde **la même graine aléatoire** pour tous les paramètres sauf la vitesse, comme dans l'article.

P̄_avoid, la moyenne de l'évitement pour une vitesse, une classe et une profondeur, peut être pré-calculée une fois par Monte-Carlo et mise en cache.

---

## 4. Effet attendu de chaque stratégie sur chaque terme

| Scénario | λ·t (rencontres) | P_surface | 1 − P_avoid | P_lethal | Coût pour le trafic |
|---|---|---|---|---|---|
| 1. Référence | — | — | — | — | — |
| 2. Vitesse réduite en zone sensible | ≈ identique par km | — | ↓ (plus de temps pour plonger) | ↓↓ | durée ↑ |
| 3. Déviation de route | ↓ (moins de km dans les cellules denses) | — | — | — | distance ↑, durée ↑ |
| 4. Combinaison | ↓ | — | ↓ | ↓↓ | les deux ↑ |

Comme les termes se multiplient, la combinaison devrait réduire le risque **plus** que chaque mesure seule. C'est exactement l'hypothèse du projet. Le modèle permet aussi de quantifier ce que la combinaison coûte en durée et en distance.

---

## 5. Adapter aux Canaries : paramètres à remplacer

> **Fait (16/11) :** quatre espèces sont paramétrées dans `server/internal/collision/species.go` : cachalot, baleine à bec de Cuvier, globicéphale tropical et rorqual de Bryde. Chaque valeur est sourcée ou marquée comme hypothèse dans `docs/sources/SOURCES.md`. Les champs `StateBudget` (budget-temps par état) et `Unresponsive` (états sans réaction au navire) ont été ajoutés à `Species`.

Les valeurs ci-dessus décrivent la **baleine franche de l'Atlantique Nord**, qui n'est pas présente aux Canaries. Pour chaque espèce retenue (cachalot, rorquals, globicéphale tropical, baleines à bec…), il faut sourcer :

| Paramètre | Où chercher |
|---|---|
| Longueur moyenne et écart-type, ratio largeur/longueur | morphométrie par espèce |
| Distribution de la vitesse de nage | études par balisage ou par suivi théodolite |
| **% du temps au-dessus de 5 m et de 15 m** (P_surface) | **paramètre le plus sensible** ; données de balises de plongée (DTAG) aux Canaries |
| Vitesse de descente | mêmes balises |
| Distance de réaction | souvent inconnue ; garder 10–1200 m et faire une analyse de sensibilité |
| Létalité | le GLM est calibré sur les **grands mysticètes**. Il reste applicable avec `Not Humpback` pour les grands cétacés, mais il est **hors domaine pour les petits odontocètes** (dauphins, globicéphales) : à signaler comme limite méthodologique |

Côté navires : les ferries rapides inter-îles (vitesses élevées et longueurs proches du seuil des 106 m) déterminent la classe et donc la létalité. Il faut regarder attentivement de quel côté du seuil L/XL ils tombent. Leur tirant d'eau réel peut aussi remplacer les valeurs génériques (5 ou 15 m) quand l'AIS le fournit.

---

## 6. Limites à mentionner dans le rapport

- Le modèle de rencontre suppose des déplacements **aléatoires dans la cellule**. Les vraies routes de ferries sont fixes, d'où l'intérêt de cellules plus petites que 10 km près des ports.
- L'évitement est le terme le plus incertain. Sans évitement, l'article obtient une mortalité irréaliste. Avec leur paramétrage, l'évitement est presque toujours réussi sous 350 ft.
- Le navire ne cherche pas activement à éviter le cétacé. On peut l'ajouter comme une extension.
- La létalité ne dépend que de la vitesse et de la classe de longueur, pas de la masse réelle du navire.
- Les collisions réelles sont sous-déclarées. Une validation n'est possible qu'en ordre de grandeur, à partir des échouages : 83 collisions recensées entre 1985 et 2014 (voir les sources du README).

## Sources

- Blondin H. et al. (2025). *Vessel strike encounter risk model informs mortality risk for endangered North Atlantic right whales along the United States east coast.* Sci. Rep. 15:736. doi:10.1038/s41598-024-84886-z, PMC11699073
- Code et données du modèle : github.com/SEFSC/VesselStrikeRiskModel
- Garrison L.P. et al. (2025). *The effects of vessel speed and size on the lethality of strikes of large whales in U.S. waters.* Front. Mar. Sci. 11:1467387
- Martin J. et al. (2016). *A quantitative framework for investigating risk of deadly collisions between marine wildlife and boats.* Methods Ecol. Evol. 7:42–50
- McKenna M.F. et al. (2015). *Simultaneous tracking of blue whales and large ships…* Endang. Species Res. 27:219–232

---

## 7. Architecture du code (mis à jour le 29/11)

Le moteur est le module Go `server`, déclaré par `server/go.mod`. Toutes les commandes se lancent depuis `server/`.

```
server/
├── go.mod
├── cmd/simulation/    serveur REST + WebSocket piloté par le plugin QGIS (INTEGRATION_QGIS.md)
├── cmd/batch/         calcul en lot : bilan dans le terminal, journal CSV, comparaison de scénarios
├── internal/
│   ├── collision/     formules (rencontre, évitement, létalité) + paramètres d'espèces (sources : docs/sources/SOURCES.md)
│   ├── env/           Environment : grille, projection UTM, routes, zones, bruit, corps physiques, Resolve()
│   ├── simulation/    interface Agent, BaseAgent (goroutine), SimulationMA ; Runtime (états, cadence,
│   │                  paramètre ship_speed, messages WebSocket)
│   ├── agents/        Vessel (un profil par type de navire), FishingBoat (pêche et petits
│   │                  bateaux sans AIS), WhaleWatchingBoat, Whale
│   ├── scenario/      scénario des Canaries (bathymétrie, trafic, habitat et effectifs, zones réglementées)
│   └── api/           REST et WebSocket
└── data/              bathymetrie/, trafic/, cetaces/, bruit/, zones/ (chacun avec un README.md)
```

Les données de `data/` ont été préparées hors du dépôt par des scripts Python (isobathes EMODnet -> grille de profondeur ; densités AIS + horaires -> routes et débits par moindres carrés non négatifs ; coordonnées des textes officiels -> zones). Ces scripts et les données brutes ne sont pas versionnés.

### Rôles

| Élément | Possède | Fait |
|---|---|---|
| `SimulationMA` | `env`, `agts []Agent`, `objects []env.Object` | `Start()` lance une goroutine par agent, `Step()` exécute un pas, `Close()` arrête les agents, `Run()` enchaîne le tout ; `log()` écrit le CSV ; `print()` affiche le bilan |
| `Runtime` | une `SimulationMA`, état (`ready`, `running`, `paused`, `finished`), paramètre `ship_speed` | appelle `Step()` à la cadence demandée, applique les commandes de l'API entre deux pas, publie les messages WebSocket |
| `Agent` (interface) | — | `Start()`, `Percept(*env.Environment)`, `Deliberate()`, `Act(*env.Environment)`, plus `ID()` et `SyncChan()` |
| `env.Environment` | grille, objets, **corps physiques** (position, vitesse, état) des navires et cétacés, statistiques | répond aux perceptions, applique les actions, calcule les collisions (`Resolve`) |
| `env.Object` | — | entités passives perçues par les agents : `Route` et `*RegulatedZone` (polygone et règles par type : limite de vitesse, interdiction, pêche interdite). `Port` sert de port d'attache aux bateaux d'observation |
| `Vessel` (et `FishingBoat`) | routes de son type, vitesse de croisière, phase (en route, à quai, en pêche…) | perçoit la limite de vitesse locale, choisit sa route et sa vitesse, avance |
| `Whale` | espèce, état comportemental, générateur aléatoire propre | change d'état (budget-temps), marche aléatoire corrélée, accepte ou refuse un déplacement selon la densité (Metropolis) |

### Un pas de temps

```
SimulationMA.Run
 ├─ phase PERCEPTION : Tick envoyé à chaque goroutine -> Percept + Deliberate   (en parallèle, env en lecture)
 ├─ barrière (WaitGroup)
 ├─ phase ACTION     : Tick envoyé à chaque goroutine -> Act                   (en parallèle, chacun ne modifie que son corps)
 ├─ barrière
 ├─ env.Resolve()    : couples (navire, cétacé) d'une même cellule -> espérance + tirage   (seul)
 └─ log() / print()
```

Choix de conception :
- **Deux phases séparées par une barrière.** Aucun agent ne perçoit un monde déjà modifié par un autre pendant le même pas, ce qui garantit l'équité.
- **Les collisions sont calculées par l'environnement, pas par les agents.** Un navire ne « décide » pas de heurter un cétacé : la collision est un phénomène physique.
- **Reproductible.** Chaque cétacé a son propre générateur aléatoire, et `Resolve` parcourt les couples triés par identifiant. À graine égale, le résultat est identique quel que soit l'ordre d'exécution des goroutines (testé sous `go test -race`). On peut donc comparer deux scénarios avec la même graine.
- **`Percept` reçoit un pointeur `*env.Environment`, pas une valeur.** Copier `Environment` copierait le mutex, ce que `go vet` signale, et ne copierait pas réellement les maps. La lecture seule est garantie par les phases et par des accesseurs qui renvoient des copies.
- **Le corps physique appartient à l'environnement, la décision à l'agent.** C'est ce qui évite les cycles d'import entre paquets et les accès concurrents.

### Lancer

```
cd server
go run ./cmd/simulation                         # serveur pour le plugin QGIS
go run ./cmd/batch                              # référence, 7 jours, CSV dans simulation.csv
go run ./cmd/batch -limite-zmpv 10 -days 30     # scénario 2 : 10 nœuds dans la zone maritime particulièrement vulnérable
go run ./cmd/batch -ship-speed 10 -days 30      # 10 nœuds au plus pour tous les navires (paramètre ship_speed)
go test -race ./...
```

### Prochaines étapes

- ~~Bathymétrie réelle~~ : fait le 26/11. Isobathes EMODnet 2022 interpolées sur une grille de 1 km (UTM 28N), lue par `env.LoadESRIASCII` ; ports recalés sur l'eau ; routes vérifiées contre la terre. Les profondeurs supérieures à 2000 m sont codées 2000 (voir `server/data/bathymetrie/README.md`).
- ~~Routes par type de navire~~ : fait le 26/11. Cinquante routes sont extraites des densités AIS EMODnet/EMSA 2022–2025 (script de préparation, hors dépôt) et chargées comme objets `env.Route`. Il y a cinq types de navires, chacun n'empruntant que les routes de son type. Ils sont créés par `agents.NewVesselOfType` et ne diffèrent que par leur profil (`agents.Profiles`), sauf la pêche :
  - passager (`Vessel`) : ligne régulière, retour sur la même ligne 9 fois sur 10 ;
  - cargo et pétrolier (`Vessel`) : transit d'un bord à l'autre de la zone, ou escale ;
  - pêche (`FishingBoat`) : sortie, pêche lente sur place, puis retour au port ;
  - autre (`Vessel`) : remorqueurs, pilotes, plaisance avec AIS…

  La taille de chaque flotte est déduite du trafic par la loi de Little ; le paramètre `-trafic` sert à la recaler. Les statistiques de risque sont aussi données par type de navire (affichage et CSV).
- ~~Flottes sous-estimées~~ : corrigé le 26/11, en trois volets.
  1. **Débits ajustés sur les cartes** : environ 300 routes candidates par type, dont on ajuste les débits par moindres carrés non négatifs (blocs de 10 km) pour reproduire les km·trajets de la carte EMSA. Un facteur de complétion par type reporte le trafic diffus restant (option `-completer`, active par défaut). Les routes portent maintenant 45 à 67 % du trafic, contre 7 à 26 % auparavant ; avec la complétion, 100 % des km·trajets.
  2. **Ferries calés sur les horaires** des compagnies : 9 lignes, dans `server/data/trafic/horaires_ferries.csv`. Constat en chemin : EMSA range les ferries rapides en « autre ». Ces lignes servent de routes fantômes pour le type `autre`, afin de ne pas compter ce trafic deux fois.
  3. **Navires sans AIS** :
     - agent `WhaleWatchingBoat` (type `observation`) : 41 bateaux sous licence au sud-ouest de Tenerife, qui **vont vers** les cétacés en respectant la réglementation (60 m, 4 nœuds dans les 300 m, 30 min au plus) ;
     - agent « petit » : bateaux de moins de 12 m, au nombre de (3,5 − 1) × la flotte de pêche, d'après le facteur de Blondin et al. 2025.

  Effet sur 30 jours simulés (graine 1, sans limite de vitesse ; une seule réalisation, à répéter sur plusieurs graines) :

  | Version | Agents navires | E[rencontres] | E[collisions] | E[morts] |
  |---|---|---|---|---|
  | Avant (50 routes, débits médians) | 15 | 0,19 | 0,015 | 0,015 |
  | + débits ajustés et horaires | 75 | 1,17 | 0,092 | 0,082 |
  | + complétion | 128 | 1,71 | 0,127 | 0,113 |
  | + petits bateaux et observation | 204 | 4,22 | 0,150 | 0,128 |

  Les bateaux d'observation multiplient les rencontres, mais leurs collisions sont peu létales (moins de 4 nœuds près des animaux). Seules 9 % des sorties trouvent un cétacé, contre plus de 90 % en réalité : c'est un signe que les effectifs fictifs de globicéphales sont bien trop faibles dans le sud-ouest de Tenerife. Ce taux de réussite fournit **une cible de calibrage** pour les densités de cétacés.
- ~~Effectifs et habitat réalistes des cétacés~~ : fait le 26/11 (`internal/scenario/habitat.go`, `data/cetaces/`). La densité vaut préférence de profondeur × poids de l'île la plus proche × distance à la côte, et l'effectif est calé sur une estimation publiée par espèce :

  | Espèce | Profondeur préférée | Calage | Effectif simulé |
  |---|---|---|---|
  | Cachalot | croissante jusqu'à 1500 m | 224 dans les eaux territoriales (Fais 2016) | 382 |
  | Globicéphale | 900–1200 m, près des côtes | 636 au SO de Tenerife | 1665 |
  | Cuvier | pic vers 1000 m (325–1660 m) | 47 à El Hierro | 350 |
  | Bryde | > 100 m, côtier, saisonnier | 30 en haute saison | 30 (juin) |

  Nouveaux paramètres : `-mois` (saison du Bryde), `-cetaces` (multiplicateur) et `-export-habitat` (cartes pour QGIS). Les poids hors des zones de référence restent des hypothèses.

  **Contrôles.**
  - Sorties d'observation : 93 % trouvent des cétacés, contre 9 % avec les effectifs fictifs.
  - Mortalité sur 30 jours (juin) : 4,7 morts attendues, contre 0,13 auparavant. La limite à 13 nœuds dans l'ancienne zone fictive (supprimée depuis) la réduisait de 16 %, surtout pour les globicéphales et les ferries.
  - Cachalot : environ 17 morts par an simulées, contre au moins 2,3 échouages par an avec des traces de collision. Le modèle surestime probablement le risque, et c'est la prochaine chose à calibrer : rencontre aléatoire dans la cellule, évitement, complétion des flottes.
  - Bateaux d'observation : 1,3 collision attendue par mois en juin. Le modèle de rencontre aléatoire dans une cellule de 1 km surestime sans doute leur risque, puisqu'ils restent à au moins 60 m des animaux.

  Correctif au passage : `EncounterRate` donnait NaN quand le bateau et le cétacé avaient exactement la même vitesse (bateau d'observation qui suit un animal). α est désormais plafonné à 1, et un test couvre ce cas.
- ~~Bruit des navires et fuite des cétacés~~ : fait le 26/11 (`internal/env/noise.go`, `internal/agents/whale.go`, `data/bruit/`).
  - **Niveau source par type** : mesures de Veirs et al. 2016, et des bateaux d'observation de Tenerife pour ce type. +15,4 dB par décade de vitesse.
  - **Propagation** : perte de 18,6 · log10(r), ombre de −12 dB devant l'étrave, somme des intensités de tous les navires.
  - **Réaction** : chaque cétacé a un seuil individuel tiré selon son espèce. Au-dessus, il fuit à l'opposé des navires. Seuils moyens : Cuvier 122 dB, globicéphale 120 dB, cachalot 140 dB, Bryde 150 dB. Pas de réaction au repos.
  - **Résultat sur 30 jours** : la fuite réduit les morts attendues de 36 % (globicéphale) et 43 % (Cuvier), sans effet sur le cachalot et le Bryde. Total −10 %, et −20 % combinée à la limite de 13 nœuds de l'ancienne zone fictive.
  - **Options** : `-bruit=false` (exposition calculée, sans réaction) et `-export-bruit` (carte du bruit moyen pour QGIS). Statistiques d'exposition (heures au-dessus de 120 et 140 dB, fuites) dans l'affichage et le CSV.
- ~~Zones réglementées réelles~~ : fait le 26/11 (`internal/env/zones.go`, `internal/scenario/zones.go`, `data/zones/`). La zone sensible fictive et l'option `-limit` sont supprimées.
  - **Zones à éviter de l'OMI** (MEPC.134(53)) : cinq zones interdites aux pétroliers, sauf escale. Une route qui en traverse une sans escale est retirée au chargement ; aucune ne l'est, car les routes AIS les évitent déjà.
  - **Réserves marines** de La Restinga, La Palma et La Graciosa, coordonnées des arrêtés publiés au BOE : pêche interdite dans les réserves intégrales, 10 nœuds dans celle de La Palma.
  - **Zone maritime particulièrement vulnérable** : aucune limite en vigueur ; elle sert au scénario `-limite-zmpv N`.
  - **Règles espagnoles non modélisées** : 3 nœuds dans la bande de baignade (200 m devant les plages, 50 m ailleurs) et à l'entrée des ports. Elles s'appliquent à quelques centaines de mètres de la côte, sous la résolution de 1 km.
  - **Résultat sur 8 jours** : les règles en vigueur ne changent rien (E[morts] identique, 1,306). Avec 10 nœuds dans la ZMPV : 0,760, soit −42 % (globicéphale −64 %, Bryde −36 %, ferries −72 %). Les ferries font deux fois moins de distance, faute de temps pour leurs rotations : une partie de la baisse vient d'un trafic moindre.
- ~~Intégration au dépôt du groupe~~ : fait le 29/11. Le modèle remplace le prototype de moteur dans `server/` ; l'API REST et WebSocket et le plugin QGIS sont conservés. Le `Runtime` pilote la `SimulationMA` pas à pas ; le paramètre `ship_speed` limite la vitesse de tous les navires (nœuds) ; les collisions et les indicateurs sont envoyés au plugin. Sur 5 graines (30 jours, juin) : 3,9 ± 0,7 morts attendues.
- Remplacer la préférence de profondeur par de vrais modèles d'habitat, s'ils sont disponibles (densités de cachalots de Fais 2016, modèles de l'Université de La Laguna).
- Faire partir les ferries à heures fixes. Leurs débits annuels suivent déjà les horaires, mais les départs sont encore aléatoires (escale de 45 min en moyenne).
- Modéliser le risque des bateaux d'observation par la géométrie réelle (distance au cétacé) plutôt que par le taux de rencontre aléatoire dans la cellule de 1 km : ce taux surestime probablement leur risque, puisqu'ils restent à au moins 60 m.
- Ajouter une stratégie de déviation de route (scénario 3) : un `Vessel` avec une route alternative, ou un recalcul A* pondéré par la densité.
- Réduire le volume envoyé au plugin QGIS (environ 2 600 entités par pas) : fréquence d'envoi, cétacés en option.
