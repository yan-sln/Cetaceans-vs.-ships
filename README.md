<h1 align="center">Cetaceans vs. ships</h1>
<p align="center">
  <img src="./plugin-qgis/resources/icon.png" alt="Plugin Icon">
</p>

<p align="center">
Plugin QGIS de simulation multi-agents pour l'optimisation du trafic maritime face au risque de collision avec les cétacés aux Canaries.
</p>

<p align="center">
<a href="https://qgis.org/">
  <img src="https://img.shields.io/badge/QGIS-4.4+-green.svg">
</a>
<img src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey.svg">
<a href="https://www.python.org/">
  <img src="https://img.shields.io/badge/Python-3.12+-yellow.svg">
</a>
<a href="https://go.dev/">
  <img src="https://img.shields.io/badge/Go-1.27+-blue.svg">
</a>
</p>


# ⚡ Quick Start

### <kbd>[**Télécharger le plugin**](https://github.com/yan-sln/Cetaceans-vs.-ships/blob/main/plugin.zip)</kbd>

## Descriptif du projet

Les eaux des îles Canaries sont fréquentées à la fois par des navires assurant le transport de passagers et de marchandises, et par plusieurs espèces de cétacés. "Collisions between vessels and cetaceans globally are an issue of growing concern. Since large ships reached travelling speeds greater than 14 knots around the 1950ies, collisions with vessels have increased and today affect a rising number of cetacean populations (Laist et al. 2001)."\[1]

Ce projet consiste à développer une simulation multi-agents pour étudier ces interactions. Chaque navire sera représenté par un agent doté de caractéristiques et de règles de déplacement propres. Le modèle intégrera également les contraintes géographiques du milieu marin et la répartition spatiale des zones fréquentées par les cétacés.

Plusieurs configurations du trafic seront comparées : une situation de référence sans mesure supplémentaire, une réduction de la vitesse des navires dans les zones sensibles, une adaptation de leurs trajectoires en fonction de la présence des cétacés, puis une combinaison de ces mesures.

La simulation permettra ainsi d'étudier les effets de ces stratégies sur les interactions entre navires et cétacés, mais aussi sur les conditions de navigation. Les résultats dépendront des hypothèses retenues et de la qualité des données disponibles, notamment pour représenter les déplacements des animaux et leur présence à proximité de la surface.

## Question de recherche

Dans quelle mesure la réduction de la vitesse des navires et l'adaptation de leurs trajectoires dans les zones fréquentées par les cétacés permettent-elles de réduire le risque de collision aux îles Canaries, sans entraîner de perturbations excessives du trafic maritime ?

L'hypothèse étudiée est que la combinaison d'une réduction ciblée de la vitesse et d'un ajustement des routes peut réduire davantage le risque de collision que l'application isolée de chacune de ces mesures. La simulation devra déterminer si ce gain écologique s'accompagne de délais ou de distances supplémentaires pour les navires.

## Indicateurs clefs

|Indicateur|Ce qu'il permet d'évaluer|
|---|---|
|**Nombre de collisions simulées**|Comparer le nombre d'événements de collision entre les différentes stratégies.|
|**Risque de collision**|Mesurer la fréquence ou la probabilité des situations dans lesquelles un navire et un cétacé entrent dans une configuration de collision.|
|**Mortalité estimée des cétacés**|Estimer les conséquences biologiques des collisions à partir d'une probabilité de mortalité conditionnelle à une collision.|
|**Durée moyenne des trajets**|Mesurer les retards associés aux mesures de régulation.|
|**Distance moyenne parcourue par les navires**|Évaluer les détours imposés par l'adaptation des trajectoires.|
|**Répartition spatiale du risque**|Repérer les secteurs où les interactions entre navires et cétacés sont les plus fréquentes et observer leur évolution selon les stratégies.|

Le nombre de collisions et la mortalité estimée seront deux indicateurs distincts. Une collision simulée ne correspond pas nécessairement à la mort d'un animal. L'estimation de la mortalité devra donc intégrer la probabilité de décès associée aux caractéristiques de chaque collision, notamment la vitesse du navire.

## Résultat attendu

Le projet doit permettre de comparer les stratégies de régulation selon deux dimensions : la réduction du risque pour les cétacés et les contraintes supplémentaires imposées au trafic maritime.

Il s'agira notamment de déterminer si une stratégie combinant réduction de vitesse et adaptation des trajectoires apporte un meilleur compromis que des mesures appliquées séparément. La simulation pourra également faire apparaître les secteurs où la superposition entre trafic maritime et présence des cétacés justifie une attention particulière.

Les résultats constitueront une base d'aide à l'analyse des mesures de prévention. Ils ne prétendront pas prédire exactement le nombre de collisions réelles, mais permettront de comparer des scénarios à partir d'hypothèses explicites et de données géographiques et biologiques disponibles.


## Glossary:
- **Automatic identification system** (AIS) is an automatic tracking system that uses transponders on ships and is used by vessel traffic services.

## Sources:
- Calcul collision léthale https://www.wwf.fr/sites/default/files/doc-2017-07/16_rapport_trafic_maritime_et_risques_de_collisions_avec_les_grands_cetaces_sanctuaire_pelagos.pdf

- Vessel strike encounter risk model https://www.researchgate.net/publication/387706146_Vessel_strike_encounter_risk_model_informs_mortality_risk_for_endangered_North_Atlantic_right_whales_along_the_United_States_east_coast

- Study of the Inter-Island Maritime Traffic with respect to Collisions between Ships and Cetaceans in the Canary Islands \[1] https://www.researchgate.net/profile/Fabian-Ritter-6/publication/242190031_Quantification_of_ferry_traffic_in_the_Canary_Islands_Spain_and_its_implications_for_collisions_with_cetaceans/links/0c960528e276b848be000000/Quantification-of-ferry-traffic-in-the-Canary-Islands-Spain-and-its-implications-for-collisions-with-cetaceans.pdf
- A Quantification of Ferry Traffic in the Canary Islands (Spain) and its Significance for Collisions with Cetacean https://www.researchgate.net/profile/Jose-Grassa/publication/337567385_Study_of_the_Inter-Island_Maritime_Traffic_with_respect_to_Collisions_between_Ships_and_Cetaceans_in_the_Canary_Islands/links/5dde990e299bf10bc32b7f66/Study-of-the-Inter-Island-Maritime-Traffic-with-respect-to-Collisions-between-Ships-and-Cetaceans-in-the-Canary-Islands.pdf

- Collisions (83) 1985-2014: https://datosdelanzarote.lztic.com/media/item/docs/Colisiones-cet%C3%A1ceos-con-embarcaciones-(2000-2014)-20181205140118697Colisiones-2000-2014.pdf
- Cétacés échoués (938) 2000-2018 : https://datosdelanzarote.lztic.com/media/item/docs/Estad%C3%ADsticas-de-varamientos-de-cet%C3%A1ceos-en-Canarias-(2000-2018)-20190612154619470Cet%C3%A1ceos-2000-2018.pdf

- Whale superhighways : https://wwfwhales.org/news-stories/protecting-blue-corridors-report


## Risques méthodologiques

- Observations biologiques biaisées.
- Des données comportementales manquantes.
- Les collisions réelles sont sous-déclarées.

# 📦 Installation du Plugin

## Depuis le ZIP

1. [Télécharger le plugin en zip](https://github.com/yan-sln/Cetaceans-vs.-ships/blob/main/plugin.zip) ;
2. Ouvrir QGIS ;
3. Aller dans : `Extensions → Installer/Gérer les extensions`
4. Choisir : `Installer depuis un ZIP`
5. Sélectionner l'archive ;
6. Activer le plugin.

## Depuis les sources

### Linux

```bash
ln -s /chemin/vers/plugin-qgis \
~/.local/share/QGIS/QGIS4/profiles/default/python/plugins/plugin-qgis
```

### macOS

```bash
ln -s /chemin/vers/plugin-qgis \
~/Library/Application\ Support/QGIS/QGIS4/profiles/default/python/plugins/plugin-qgis
```

### Windows

Créer un lien symbolique ou copier le dossier dans :

```text
C:\Users\<user>\AppData\Roaming\QGIS\QGIS3\profiles\default\python\plugins\
```

Puis dans QGIS :

```text
Extensions → Gérer/Installer les extensions → Sécateur → Activer
```

# 🛠️ Développement

## Structure du projet

```text
Cetaceans-vs.-ships/
├── plugin-qgis/                  # Plugin Python / PyQGIS intégré à QGIS
│   ├── controllers/              # Contrôle des interactions et des échanges avec le serveur
│   ├── resources/                # Ressources du plugin, dont l'icône
│   ├── services/                 # Services applicatifs et communication
│   ├── ui/                       # Interface utilisateur
│   ├── __init__.py               # Point d'entrée du plugin QGIS
│   ├── main.py                   # Initialisation du plugin
│   ├── metadata.txt              # Métadonnées reconnues par QGIS
│   ├── pyproject.toml            # Configuration et dépendances Python
│   ├── uv.lock                   # Versions verrouillées des dépendances Python
│   └── README.md
├── server/                       # Serveur et futur moteur de simulation Go
│   ├── cmd/                      # Emplacement prévu pour les exécutables
│   ├── go.mod                    # Module et dépendances Go
│   └── README.md
├── docs/                         # Documentation du projet
│   ├── architecture/             # Architecture des composants et échanges
│   ├── sources/                  # Documents et références documentaires
│   └── user-guide/               # Emplacement prévu pour le guide utilisateur
├── contracts/                    # Contrats des interfaces entre composants
│   └── openapi.yaml              # Description de l'API REST
├── deployment/                   # Configuration de déploiement
│   └── compose.yaml              # Services Docker Compose
├── .gitignore
└── README.md                     # Présentation générale du projet
```

Le plugin QGIS fournit l'interface qui contrôle la simulation. Les dossiers `ui/`, `controllers/` et `services/` sont les emplacements des différentes parties du plugin ; `resources/` contient actuellement son icône. Le serveur Go porte le moteur de simulation (une goroutine par agent, données réelles des Canaries), tandis que le contrat OpenAPI décrit son interface REST et ses messages WebSocket. La documentation d'architecture précise la séparation des responsabilités et les échanges entre ces composants.

### README des composants

- [README du plugin QGIS](plugin-qgis/README.md) : installation de l'environnement Python et commandes de vérification.
- [README du serveur Go](server/README.md) : lancement du serveur et du calcul en lot, organisation du moteur, résultats de référence.
- [Modèle des agents et de collision](docs/architecture/modele_agents_collision.md) : formules, agents, boucle de simulation, choix et limites du modèle.
- [Sources des paramètres](docs/sources/SOURCES.md) : référence de chaque paramètre biologique et réglementaire.
- [Documentation d'architecture](docs/architecture/README.md) : rôles du serveur, du plugin et de QGIS, ainsi que les échanges REST et WebSocket.


### Build the QGis extension

Pour un souci de simplicité, le plugin peut être directement généré à l'aide du fichier `run.sh`.

```bash
# Rend le fichier exécutable
chmod +x run.sh
# L'exécute
./run.sh
```
