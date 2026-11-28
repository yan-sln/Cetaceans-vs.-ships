# Contrat d'intégration QGIS

## Lancement

Depuis le dossier `server/` :

```bash
go mod tidy
go run ./cmd/simulation
```

Adresse par défaut : `127.0.0.1:8765`. Elle peut être remplacée avec la variable `SIMULATION_ADDR`.

## REST

- `GET /health`
- `POST /simulation/start`
- `POST /simulation/pause`
- `POST /simulation/resume`
- `POST /simulation/restart`
- `PUT /simulation/parameters/ship_speed` avec `{"value": 12.5}`

Les commandes renvoient `{"success": true, "message": "..."}` ou un code HTTP d'erreur avec `success: false`.

## WebSocket

URL : `ws://127.0.0.1:8765/ws`.

Le premier message est un `snapshot`, suivi de `entity_updates` et `simulation_status`.

Chaque entité possède `id`, `entity_type`, `revision`, `coordinates`, `rotation` et `extra`.

- Identifiants : `ship_001`, `cetacean_001`, etc.
- `coordinates.longitude` et `coordinates.latitude` : degrés WGS84.
- `rotation` : azimut en degrés, 0 = nord, 90 = est.
- `extra.speed` : mètres par seconde.
- Routes : `routes`, avec des `waypoints` géographiques.

## Limites de cette première intégration

1. Les coordonnées du moteur sont encore des coordonnées locales X/Y en mètres. `runtime.go` les convertit provisoirement en longitude/latitude à partir d'une origine fixe proche des Canaries. Ce n'est pas une transformation géodésique de production. Il faudra définir le CRS projeté réel et remplacer cette conversion.
2. Les collisions ne sont pas calculées par le moteur actuel ; aucun événement de collision n'est donc émis.
3. Seul le paramètre `ship_speed` est actuellement pris en charge ; les autres paramètres doivent être ajoutés au fur et à mesure que leur sémantique métier est définie.
4. Le moteur actuel est séquentiel. Le runtime le protège avec un mutex ; aucune goroutine par agent n'est introduite.
5. Le snapshot contient les entités et les routes. Le plugin doit traiter les routes à partir du champ `routes` du message `snapshot`.
6. Les mises à jour d'entités sont coalescibles. En cas de client WebSocket trop lent, la connexion est fermée ; le client doit se reconnecter et demander un nouveau snapshot.
