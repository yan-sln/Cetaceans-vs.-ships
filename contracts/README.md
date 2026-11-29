# Spécification - Contrat OpenAPI du serveur Go

Le fichier `contracts/openapi.yaml` devient le contrat de référence de l'API entre le plugin QGIS et le serveur Go.

L'implémentation actuelle doit rester compatible avec les routes suivantes :

- `GET /health`
- `POST /simulation/start`
- `POST /simulation/pause`
- `POST /simulation/resume`
- `POST /simulation/restart`
- `PUT /simulation/parameters/{name}`
- `GET /ws` pour la négociation WebSocket

Les réponses REST doivent conserver le format commun :

- `success` : booléen
- `message` : chaîne descriptive

Les états de simulation sont : `ready`, `running`, `paused`, `stopped`, `finished`.

Le WebSocket doit conserver les types de messages actuellement implémentés :

- `snapshot`
- `entity_updates`
- `simulation_status`

Les identifiants des entités doivent rester stables. Le champ `revision` permet au plugin de distinguer les versions successives d'une entité.

Le paramètre actuellement pris en charge est `ship_speed`. Les autres paramètres ne doivent être annoncés comme disponibles qu'après leur implémentation effective.

Évolutions à prévoir :
- Définir et implémenter la structure des événements de collision.
- Étendre progressivement les paramètres disponibles.

Toute évolution des routes, des structures JSON ou des états doit être répercutée dans `openapi.yaml`.