# Contrat d'intégration QGIS

## Lancement

Depuis le dossier `server/` :

```bash
go mod tidy
go run ./cmd/simulation
```

Adresse par défaut : `127.0.0.1:8765`. Elle peut être remplacée avec la variable `SIMULATION_ADDR`.

Au lancement, le serveur charge les données de `data/` et construit le scénario des Canaries (environ 2 600 agents) : `/health` répond après quelques secondes. Options : `-days` (30 par défaut), `-pas-par-seconde` (10 par défaut ; un pas = 60 s simulées), `-seed`, `-mois`, `-limite-zmpv`, `-bruit`.

## REST

- `GET /health`
- `POST /simulation/start`
- `POST /simulation/pause`
- `POST /simulation/resume`
- `POST /simulation/restart`
- `PUT /simulation/parameters/ship_speed` avec `{"value": 10}`
- `PUT /simulation/parameters/steps_per_second` avec `{"value": 50}`

Les commandes renvoient `{"success": true, "message": "..."}` ou un code HTTP d'erreur avec `success: false`.

**`ship_speed`** : vitesse maximale de tous les navires, partout, **en nœuds** (nombre ≥ 0 ; `0` = aucune limite). Elle s'ajoute aux limites des zones réglementées (10 nœuds dans la réserve intégrale de La Palma, par exemple) : la plus stricte s'applique. Elle prend effet au pas suivant et est conservée lors d'un `restart`.

**`steps_per_second`** : cadence d'exécution en pas par seconde réelle (entre 1 et 200 ; 10 par défaut). Chaque pas reste fixé à 60 s simulées (`dt` inchangé). Conservé lors d'un `restart`.

**`restart`** recrée le monde avec les mêmes options (même graine) : il prend quelques secondes.

## WebSocket

URL : `ws://127.0.0.1:8765/ws`.

Le premier message est un `snapshot`, suivi de `entity_updates`, `simulation_status` et `collision`.

Chaque entité possède `id`, `entity_type`, `revision`, `coordinates`, `rotation` et `extra`.

- Identifiants : `ship_` ou `cetacean_` suivi de l'identifiant de l'agent, par exemple `ship_passager_03`, `ship_observation_12`, `cetacean_cachalot_057`.
- `coordinates.longitude` et `coordinates.latitude` : degrés WGS84, convertis exactement depuis l'UTM 28N du moteur.
- `rotation` : azimut en degrés, 0 = nord, 90 = est.
- `extra` d'un navire : `speed` (m/s), `speed_kn`, `length` (m), `vessel_type` (`passager`, `cargo`, `petrolier`, `peche`, `autre`, `petit`, `observation`), `size_class` (`S`, `M`, `L`, `XL`).
- `extra` d'un cétacé : `speed` (m/s), `species`, `size` (longueur en m), `alive`, `state` (état comportemental), `fleeing` (fuit le bruit des navires).
- Routes (dans le `snapshot`) : `id`, `name`, `vessel_type`, `waypoints` (objets `longitude`/`latitude`) et `coordinates` (même points, `[longitude, latitude]`, format lu par `LayerManager.loadRoutes`).
- `simulation_status` : `state`, `simulation_time` (s) et `statistics` : par espèce (`species`), par type de navire (`vessel_types`) et au total, les rencontres, collisions et morts attendues (`expected_*`, espérances) et les collisions et morts tirées (`collisions`, `deaths`), ainsi que `ship_speed_limit_kn` et `steps_per_second`.
- `collision` : `{"type": "collision", "simulation_time": …, "event": {"id": "collision_<run>_001", "ship_id": …, "cetacean_id": …, "simulation_time": …, "fatal": …, "coordinates": {…}, "extra": {"species", "vessel_type", "speed_kn", "size_class"}}}`, format lu par `EntityUpdater` et `LayerManager.addCollisions`. L'identifiant contient un préfixe propre à chaque monde (`<run>`), car le plugin ignore une collision dont l'identifiant est déjà dans sa couche : sans lui, les collisions d'après un redémarrage seraient perdues.

## Limites de cette intégration

1. La diffusion WebSocket est plafonnée par horloge réelle (`PublishInterval = 50 ms`, soit 20 Hz max) et les simples déplacements de cétacés sont espacés (`CetaceanPublishInterval = 500 ms`, bypass immédiat si `alive` change).
2. Seuls les paramètres `ship_speed` et `steps_per_second` sont pris en charge par l'API ; les autres options de scénario se règlent au lancement du serveur.
3. Le moteur exécute une goroutine par agent, synchronisées pas à pas. Le runtime garantit qu'un seul pas tourne à la fois et que les commandes s'appliquent entre deux pas.
4. Les mises à jour d'entités et `simulation_status` sont coalescés par `wsClient` (dernier état gagne, avec alternance pour éviter la famine du statut) sans déconnecter les clients lents ; `snapshot` et `collision` passent par une file fiable.
