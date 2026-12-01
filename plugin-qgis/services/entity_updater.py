class EntityUpdater:
    """Regroupe les changements reçus du moteur avant leur affichage."""

    def __init__(self):
        self.pending_snapshot = None
        self.pending_states = {}
        self.pending_deletions = set()
        self.pending_collisions = []

        # Dernière révision connue par entité, conservée entre deux flushs.
        self.latest_revisions = {}

    @staticmethod
    def _entity_id(entity):
        identifier = entity.get("id", entity.get("entity_id"))
        return str(identifier) if identifier is not None and str(identifier) else None

    @staticmethod
    def _revision(value, default=0):
        try:
            return int(value)
        except (TypeError, ValueError):
            return default

    def enqueue_message(self, message):
        """Enregistre un message sans effectuer de modification QGIS."""
        message_type = message.get("type")

        if message_type == "snapshot":
            entities = message.get("entities", [])
            if not isinstance(entities, list):
                raise ValueError("Le champ 'entities' du snapshot doit être une liste")

            self.pending_snapshot = message
            self.pending_states.clear()
            self.pending_deletions.clear()

            # Un snapshot constitue une nouvelle base de référence. Cela permet
            # également de repartir de révisions plus faibles après un restart.
            self.latest_revisions.clear()
            for entity in entities:
                if not isinstance(entity, dict):
                    continue
                entity_id = self._entity_id(entity)
                if entity_id is not None:
                    self.latest_revisions[entity_id] = self._revision(
                        entity.get("revision")
                    )

        elif message_type == "entity_updates":
            entities = message.get("entities", [])
            if not isinstance(entities, list):
                raise ValueError("Le champ 'entities' doit être une liste")

            for entity in entities:
                if not isinstance(entity, dict):
                    continue

                entity_id = self._entity_id(entity)
                if entity_id is None:
                    continue

                revision = self._revision(entity.get("revision"))
                previous_revision = self.latest_revisions.get(entity_id, -1)

                # Ignore les doublons et les messages arrivés en retard,
                # y compris après qu'un précédent lot a été appliqué à QGIS.
                if revision <= previous_revision:
                    continue

                self.latest_revisions[entity_id] = revision
                self.pending_states[entity_id] = entity
                self.pending_deletions.discard(entity_id)

        elif message_type == "entity_delete":
            entity_id = message.get("id", message.get("entity_id"))
            if entity_id is None or not str(entity_id):
                return

            entity_id = str(entity_id)
            revision_value = message.get("revision")
            previous_revision = self.latest_revisions.get(entity_id, -1)

            # La révision de suppression est recommandée dans le contrat Go.
            # Si elle manque, la suppression est tout de même appliquée, mais
            # une mise à jour ultérieure de révision supérieure pourra recréer
            # l'entité.
            if revision_value is not None:
                revision = self._revision(revision_value, previous_revision)
                if revision <= previous_revision:
                    return
                self.latest_revisions[entity_id] = revision

            self.pending_states.pop(entity_id, None)
            self.pending_deletions.add(entity_id)

        elif message_type == "collision":
            event = message.get("event")
            if event is None and (message.get("event_id") or message.get("id")):
                event = message
            if isinstance(event, dict):
                self.pending_collisions.append(event)

    def get_pending_batch(self):
        """Retourne une copie du lot sans vider les files en attente."""
        return {
            "snapshot": self.pending_snapshot,
            "entities": list(self.pending_states.values()),
            "deletions": list(self.pending_deletions),
            "collisions": list(self.pending_collisions),
        }

    def acknowledge_batch(self):
        """Vide les données en attente après application réussie dans QGIS."""
        self.pending_snapshot = None
        self.pending_states.clear()
        self.pending_deletions.clear()
        self.pending_collisions.clear()

    def take_pending_batch(self):
        """Compatibilité : récupère un lot et le retire immédiatement."""
        batch = self.get_pending_batch()
        self.acknowledge_batch()
        return batch

    def clear_pending_collisions(self):
        """Écarte les événements en attente lors du passage à un nouveau monde."""
        self.pending_collisions.clear()

    def clear_pending(self):
        """Vide les données en attente sans effacer les révisions connues."""
        self.acknowledge_batch()

    def clear(self):
        """Réinitialise complètement le tampon, notamment à l'arrêt."""
        self.acknowledge_batch()
        self.latest_revisions.clear()

    def has_pending_updates(self):
        return bool(
            self.pending_snapshot is not None
            or self.pending_states
            or self.pending_deletions
            or self.pending_collisions
        )
