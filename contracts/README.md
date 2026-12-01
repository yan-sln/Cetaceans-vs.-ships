# API du serveur - Cetaceans vs Ships

## 1. Rôle et responsabilités

Le serveur Go porte la logique métier de la simulation : agents, déplacements,
collisions, mortalité, stratégies de prévention, statistiques et horloge.

Le plugin QGIS contrôle le moteur et affiche les données. Il ne recalcule pas
les déplacements et ne reproduit pas les règles métier.

Le contrat de référence est `contracts/openapi.yaml`.

## 2. Canaux de communication

| Canal | Usage | Sens |
|---|---|---|
| HTTP REST | Santé, commandes et paramètres | Plugin → Go |
| WebSocket | Snapshots, mises à jour et états | Go → Plugin |

Adresses locales par défaut :

- REST : `http://127.0.0.1:8765`
- WebSocket : `ws://127.0.0.1:8765/ws`

Le plugin utilise une seule connexion WebSocket pour le flux global, et non
une connexion par navire ou par cétacé.

## 3. Endpoints REST

| Méthode | Route | Fonction |
|---|---|---|
| GET | `/health` | Disponibilité et état courant |
| POST | `/simulation/start` | Démarrer |
| POST | `/simulation/pause` | Mettre en pause |
| POST | `/simulation/resume` | Reprendre |
| POST | `/simulation/restart` | Réinitialiser |
| PUT | `/simulation/parameters/{name}` | Modifier un paramètre |

### Réponse de santé

`GET /health`

```json
{
  "status": "ready",
  "simulation_state": "ready",
  "simulation_time": 0
}
```

États possibles : `ready`, `running`, `paused`, `stopped`, `finished`.

### Réponse des commandes

```json
{
  "success": true,
  "message": "Simulation démarrée"
}
```

Une commande incompatible avec l'état courant peut répondre HTTP 409.
Une valeur de paramètre invalide peut répondre HTTP 400.

### Paramètres

Le paramètre actuellement pris en charge est `ship_speed` : vitesse maximale
de tous les navires, partout, en nœuds (nombre positif ou nul ; 0 = aucune
limite). Elle s'ajoute aux limites des zones réglementées, la plus stricte
s'applique. Elle prend effet au pas suivant et est conservée lors d'un
redémarrage.

```bash
curl -X PUT http://127.0.0.1:8765/simulation/parameters/ship_speed \
  -H "Content-Type: application/json" \
  -d '{"value": 10}'
```

Ne pas annoncer d'autres paramètres comme disponibles avant leur prise en charge
effective par le moteur Go.

## 4. WebSocket temps réel

### Connexion et cycle de vie

Le plugin ouvre `ws://127.0.0.1:8765/ws`. La route réalise une négociation
HTTP Upgrade vers WebSocket. Les messages applicatifs sont des objets JSON
transmis dans des trames texte.

Séquence attendue :

1. Le client ouvre la connexion.
2. Le serveur envoie un `snapshot` complet.
3. Le serveur transmet ensuite les `entity_updates`, `simulation_status` et
   `collision`.
4. Après une reconnexion, le serveur envoie un nouveau snapshot complet.
5. Après un redémarrage accepté, le serveur publie un nouveau snapshot
   représentant le monde réinitialisé.

### Message `snapshot`

Le snapshot contient l'état complet à un instant donné : état de simulation,
temps simulé, entités et routes.

```json
{
  "type": "snapshot",
  "simulation_time": 0,
  "state": "ready",
  "entities": [
    {
      "id": "ship_001",
      "entity_type": "ship",
      "revision": 1,
      "coordinates": {
        "longitude": -15.42,
        "latitude": 28.13
      },
      "rotation": 120.0,
      "extra": {"speed": 15.0}
    },
    {
      "id": "cetacean_001",
      "entity_type": "cetacean",
      "revision": 1,
      "coordinates": {
        "longitude": -15.40,
        "latitude": 28.15
      },
      "rotation": 90.0,
      "extra": {"species": "dolphin"}
    }
  ],
  "routes": [
    {
      "id": "route_A",
      "name": "Route A",
      "coordinates": [
        [-15.42, 28.13],
        [-15.50, 28.20]
      ]
    }
  ]
}
```

**Contrat des routes :** chaque route possède `id`, `name` et `coordinates`.
Chaque position est un tableau `[longitude, latitude]`. C'est le format
attendu par le plugin QGIS ; le serveur Go doit le produire tel quel. Le
serveur ajoute `vessel_type` (type de navire qui emprunte la route) et
`waypoints` (mêmes points sous forme d'objets `longitude` / `latitude`).

**Identifiants et attributs des entités :** `ship_` ou `cetacean_` suivi de
l'identifiant de l'agent (par exemple `ship_passager_03`,
`cetacean_cachalot_057`). Le champ `extra` contient :

- navire : `speed` (m/s), `speed_kn`, `length` (m), `vessel_type` (`passager`,
  `cargo`, `petrolier`, `peche`, `autre`, `petit`, `observation`),
  `size_class` (`S`, `M`, `L`, `XL`) ;
- cétacé : `speed` (m/s), `species`, `size` (longueur, m), `alive`, `state`
  (état comportemental), `fleeing` (fuit le bruit des navires).

Un cétacé tué reste dans le monde avec `alive: false` et une vitesse nulle.

### Message `entity_updates`

Ce message regroupe les entités modifiées depuis les transmissions précédentes.

```json
{
  "type": "entity_updates",
  "simulation_time": 1.2,
  "entities": [
    {
      "id": "ship_001",
      "entity_type": "ship",
      "revision": 13,
      "coordinates": {
        "longitude": -15.40,
        "latitude": 28.14
      },
      "rotation": 125.0,
      "extra": {"speed": 14.5}
    }
  ]
}
```

Le plugin utilise `id` pour retrouver la feature existante et `revision`
pour identifier la version. Les mises à jour de position peuvent être
regroupées côté plugin : seul le dernier état en attente d'une entité est
nécessaire pour l'affichage.

Le serveur peut regrouper plusieurs entités dans une même trame.

### Message `simulation_status`

```json
{
  "type": "simulation_status",
  "simulation_time": 60,
  "state": "running",
  "statistics": {
    "species": {
      "cachalot": {"expected_encounters": 0.02, "expected_collisions": 0.003,
                   "expected_deaths": 0.0025, "collisions": 0, "deaths": 0}
    },
    "vessel_types": {
      "passager": {"expected_encounters": 0.01, "expected_collisions": 0.002,
                   "expected_deaths": 0.0018, "collisions": 0, "deaths": 0}
    },
    "total": {"expected_encounters": 0.05, "expected_collisions": 0.004,
              "expected_deaths": 0.003, "collisions": 0, "deaths": 0},
    "ship_speed_limit_kn": 0
  }
}
```

Le serveur l'envoie après chaque pas et après chaque commande acceptée.
`statistics` contient les indicateurs cumulés par espèce, par type de navire
et au total. Les valeurs `expected_*` sont des espérances (sommes de
probabilités), stables d'une simulation à l'autre ; `collisions` et `deaths`
comptent les collisions tirées.

Le temps simulé provient de Go. Le `QTimer` du plugin cadence uniquement
l'application des changements aux couches QGIS ; il ne constitue pas
l'horloge de simulation.

### Message `collision`

Un message par collision tirée par le moteur :

```json
{
  "type": "collision",
  "simulation_time": 7260,
  "event": {
    "id": "collision_mf2k3q9a_001",
    "ship_id": "ship_cargo_12",
    "cetacean_id": "cetacean_globicephale_0231",
    "simulation_time": 7260,
    "fatal": true,
    "coordinates": {"longitude": -16.85, "latitude": 28.12},
    "extra": {"species": "globicephale", "vessel_type": "cargo",
              "speed_kn": 14.2, "size_class": "XL"}
  }
}
```

Une collision est un événement : le plugin conserve chaque occurrence et ne
les coalesce pas comme des mises à jour de position. `event.id` est unique,
y compris après un redémarrage de la simulation ou du serveur.

## 5. Règles géographiques

- Référentiel : WGS 84, EPSG:4326.
- Les coordonnées des entités sont des objets avec `longitude` et `latitude`.
- Les coordonnées des routes sont des paires `[longitude, latitude]`.
- Longitude = X ; latitude = Y.
- Les valeurs sont exprimées en degrés décimaux.

Entité :

```json
"coordinates": {
  "longitude": -15.42,
  "latitude": 28.13
}
```

Route :

```json
"coordinates": [
  [-15.42, 28.13],
  [-15.50, 28.20]
]
```

## 6. Identifiants et révisions

Les identifiants d'entités restent stables pendant la vie de l'entité.
Le plugin les utilise pour mettre à jour les features existantes plutôt que
de les supprimer et recréer à chaque rafraîchissement.

`revision` est un entier croissant pour une entité donnée. Le client peut
ignorer une mise à jour plus ancienne qu'une version déjà appliquée.

Un snapshot est l'état complet de référence et sert à la resynchronisation.

## 7. Responsabilités du plugin QGIS

Principe : **Go calcule, Python orchestre, QGIS affiche.**

- `ServerManager` : démarrage et arrêt du processus Go.
- `HttpClient` : commandes REST.
- `WebSocketClient` : connexion persistante et réception JSON.
- `SimulationController` : orchestration.
- `EntityUpdater` : regroupement des changements en attente.
- `LayerManager` : application des changements aux couches QGIS.

Les modifications des couches QGIS sont réalisées dans le thread principal.
Le client WebSocket ne manipule jamais directement les couches.

## 8. Évolutions WebSocket prévues, non encore contractuelles

Les messages ci-dessous sont des besoins identifiés. Ils ne doivent être
considérés comme implémentés que lorsque Go les émet effectivement et que
le contrat est mis à jour.

### Message unitaire `entity_update`

Un message unitaire a également été envisagé. Le protocole courant décrit
dans ce contrat utilise toutefois `entity_updates`, qui regroupe un tableau
d'entités et inclut `simulation_time` et `revision`. Ne pas remplacer le
message groupé par le message unitaire sans décision conjointe.

### Suppression d'entité

Un message de suppression devra être défini si des navires ou cétacés peuvent
disparaître du monde. Il devra au minimum identifier l'entité et son type.
Le nom et le schéma définitifs seront arrêtés avant implémentation.

## 9. Robustesse et reconnexion

- Un snapshot complet est envoyé à chaque nouvelle connexion.
- Un nouveau snapshot est publié après un redémarrage.
- Les événements non coalescibles, notamment collisions et suppressions
  lorsqu'elles seront implémentées, ne doivent pas être perdus.
- Un client trop lent pour suivre le flux est déconnecté ; il retrouve un
  état cohérent grâce au snapshot envoyé à sa reconnexion.
- Une reconnexion doit permettre de retrouver un état cohérent via snapshot.
- `simulation_time` doit être présent même lorsqu'il vaut zéro.
- Les messages inconnus ou invalides sont journalisés côté plugin sans
  interrompre QGIS.

## 10. Vérification manuelle

```bash
curl http://127.0.0.1:8765/health
curl -X POST http://127.0.0.1:8765/simulation/start
curl -X POST http://127.0.0.1:8765/simulation/pause
curl -X POST http://127.0.0.1:8765/simulation/resume
curl -X POST http://127.0.0.1:8765/simulation/restart
curl -X PUT http://127.0.0.1:8765/simulation/parameters/ship_speed \
  -H "Content-Type: application/json" \
  -d '{"value": 10}'
```

Pour tester le flux temps réel, connecter un client WebSocket à
`ws://127.0.0.1:8765/ws`. Le premier message applicatif attendu est un
`snapshot`.

## 11. Maintenance du contrat

Toute modification d'une route REST, d'un message WebSocket, d'un champ JSON,
d'un état ou d'un paramètre pris en charge doit être répercutée dans
`contracts/openapi.yaml` et dans ce README.

OpenAPI décrit les endpoints REST. L'extension `x-websocket` documente le
flux WebSocket associé. Si le protocole temps réel se complexifie ou doit
être validé par des outils dédiés, une spécification AsyncAPI distincte
pourra être ajoutée ultérieurement.
