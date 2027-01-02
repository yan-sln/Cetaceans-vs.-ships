from urllib.parse import quote

from qgis.core import (
    QgsFeature,
    QgsField,
    QgsGeometry,
    QgsLineSymbol,
    QgsPointXY,
    QgsProject,
    QgsRasterLayer,
    QgsSingleSymbolRenderer,
    QgsVectorLayer,
)
from qgis.PyQt.QtCore import QVariant

from .symbology_manager import (
    configure_cetacean_symbology,
    configure_collision_symbology,
    configure_vessel_symbology,
)


class LayerManager:
    """
    Gestion des quatre couches géographiques du plugin.

    Les couches QGIS constituent uniquement une représentation
    de l'état transmis par le moteur Go.
    """

    PROPERTY_KEY = "cetaceans_vs_ships/role"

    _ROLE_ATTRS = {
        "routes": "routes_layer",
        "ships": "ships_layer",
        "cetaceans": "cetaceans_layer",
        "collisions": "collisions_layer",
    }

    LAYER_DEFINITIONS = {
        "routes": {
            "geometry": "LineString",
            "name": "Routes",
            "fields": (
                "field=route_id:string(80)&field=route_name:string(120)&field=vessel_type:string(40)"
            ),
        },
        "ships": {
            "geometry": "Point",
            "name": "Navires",
            "fields": (
                "field=entity_id:string(80)"
                "&field=entity_type:string(80)"
                "&field=vessel_type:string(40)"
                "&field=rotation:double"
                "&field=speed:double"
                "&field=length:double"
                "&field=revision:integer"
            ),
        },
        "cetaceans": {
            "geometry": "Point",
            "name": "Cétacés",
            "fields": (
                "field=entity_id:string(80)"
                "&field=entity_type:string(80)"
                "&field=rotation:double"
                "&field=speed:double"
                "&field=size:double"
                "&field=revision:integer"
                "&field=alive:integer"
                "&field=species:string(80)"
            ),
        },
        "collisions": {
            "geometry": "Point",
            "name": "Collisions",
            "fields": (
                "field=event_id:string(80)"
                "&field=ship_id:string(80)"
                "&field=cetacean_id:string(80)"
                "&field=simulation_time:double"
                "&field=fatal:integer"
            ),
        },
    }

    def __init__(self):
        self.project = QgsProject.instance()

        self.routes_layer = None
        self.ships_layer = None
        self.cetaceans_layer = None
        self.collisions_layer = None

        # Identifiant métier -> FID QGIS
        self.ship_fids = {}
        self.cetacean_fids = {}
        self.collision_fids = {}

        # Instrumentation agrégée, consommée par le contrôleur toutes les ~5 s.
        # Cache les indices des champs : indexFromName() est coûteux lorsqu'il
        # est invoqué plusieurs fois pour chacune des ~2 500 entités par lot.
        self.field_indexes = {}
        # État attributaire/géométrique local pour éviter les écritures provider
        # lorsque une valeur n'a pas changé entre deux lots.
        self.entity_attribute_cache = {"ships": {}, "cetaceans": {}}
        self.entity_coordinate_cache = {"ships": {}, "cetaceans": {}}

    @staticmethod
    def isLayerValid(layer):
        """Indique si la couche QGIS existe encore côté C++ et reste valide."""
        if layer is None:
            return False
        try:
            return bool(layer.isValid())
        except RuntimeError:
            return False

    def _getLiveLayer(self, role):
        """Retourne la couche si elle est valide, sinon nettoie son état."""
        layer = getattr(self, self._ROLE_ATTRS[role])
        if self.isLayerValid(layer):
            return layer
        if layer is not None:
            setattr(self, self._ROLE_ATTRS[role], None)
            self.field_indexes.pop(role, None)
            if role == "ships":
                self.ship_fids.clear()
                self.entity_attribute_cache["ships"].clear()
                self.entity_coordinate_cache["ships"].clear()
            elif role == "cetaceans":
                self.cetacean_fids.clear()
                self.entity_attribute_cache["cetaceans"].clear()
                self.entity_coordinate_cache["cetaceans"].clear()
            elif role == "collisions":
                self.collision_fids.clear()
        return None

    def getLayers(self):
        """Retourne les quatre couches encore valides (ou None)."""
        return {role: self._getLiveLayer(role) for role in self._ROLE_ATTRS}

    # ---------------------------------------------------------
    # INITIALISATION
    # ---------------------------------------------------------

    def add_basemap_layers(self):
        """Ajoute les fonds OpenStreetMap et OpenSeaMap au projet."""

        project = QgsProject.instance()
        root = project.layerTreeRoot()

        basemaps = [
            {
                "name": "Seamarks",
                "url": "https://t1.openseamap.org/seamark/{z}/{x}/{y}.png",
            },
            {
                "name": "OpenSeaMap",
                "url": "https://a.tile.openstreetmap.org/{z}/{x}/{y}.png",
            },
        ]

        for basemap in basemaps:
            name = basemap["name"]

            # Éviter les doublons lors d'une réinitialisation
            existing = project.mapLayersByName(name)
            if existing:
                continue

            url = quote(
                basemap["url"],
                safe=":/?&=%{}",
            )

            uri = f"type=xyz&url={url}&zmin=0&zmax=19&crs=EPSG3857"

            layer = QgsRasterLayer(uri, name, "wms")

            if not layer.isValid():
                self.logger.warning(
                    f"Impossible de charger le fond cartographique : {name}"
                )
                continue

            # Ajouter sans insertion automatique dans l'arbre
            project.addMapLayer(layer, False)

            # Ajouter tout en bas de l'arborescence
            root.addLayer(layer)

    def initializeLayers(self):
        """Crée ou retrouve les quatre couches du plugin."""

        layers = {}

        for role, definition in self.LAYER_DEFINITIONS.items():
            layer = self._findExistingLayer(role)

            if layer is None:
                layer = self._createLayer(role, definition)

            self._ensureOptionalFields(role, layer)
            layers[role] = layer

        self.routes_layer = layers["routes"]
        self.ships_layer = layers["ships"]
        self.cetaceans_layer = layers["cetaceans"]
        self.collisions_layer = layers["collisions"]

        # Configuration des symbologies
        configure_cetacean_symbology(self.cetaceans_layer)
        configure_vessel_symbology(self.ships_layer)
        configure_collision_symbology(self.collisions_layer)

        # Symbologie des routes
        route_symbol = QgsLineSymbol.createSimple(
            {
                "line_color": "#be94f7",
                "line_width": "0.2",
                "line_width_unit": "MM",
            }
        )

        self.routes_layer.setRenderer(QgsSingleSymbolRenderer(route_symbol))
        self.routes_layer.triggerRepaint()

        self._rebuildIndexes()

        # Fonds cartographiques : toujours en bas de l'arborescence
        self.add_basemap_layers()

        return layers

    def _findExistingLayer(self, role):
        """Retrouve une couche appartenant au plugin."""

        for layer in self.project.mapLayers().values():
            if not self.isLayerValid(layer):
                continue
            try:
                if layer.customProperty(self.PROPERTY_KEY) == role and isinstance(
                    layer, QgsVectorLayer
                ):
                    return layer
            except RuntimeError:
                continue

        return None

    @staticmethod
    def _ensureOptionalFields(role, layer):
        """Ajoute les champs récents aux couches mémoire déjà présentes."""
        additions = {
            "routes": [
                ("vessel_type", QVariant.String, 40),
            ],
            "ships": [
                ("vessel_type", QVariant.String, 40),
            ],
            "cetaceans": [
                ("alive", QVariant.Int, 0),
                ("species", QVariant.String, 80),
            ],
        }.get(role, [])
        missing = [
            QgsField(name, field_type, len=length)
            if length
            else QgsField(name, field_type)
            for name, field_type, length in additions
            if layer.fields().indexFromName(name) < 0
        ]
        if missing:
            provider = layer.dataProvider()
            if not provider.addAttributes(missing):
                raise RuntimeError(
                    f"Impossible d'ajouter des champs à la couche {role}"
                )
            layer.updateFields()

    def _createLayer(self, role, definition):
        """Crée une couche mémoire EPSG:4326."""

        uri = f"{definition['geometry']}?crs=EPSG:4326&{definition['fields']}"

        layer = QgsVectorLayer(
            uri,
            definition["name"],
            "memory",
        )

        if not layer.isValid():
            raise RuntimeError(f"Impossible de créer la couche {role}")

        layer.setCustomProperty(self.PROPERTY_KEY, role)

        self.project.addMapLayer(layer)

        return layer

    # ---------------------------------------------------------
    # INDEX DES ENTITES
    # ---------------------------------------------------------

    def _rebuildIndexes(self):
        """Reconstruit les correspondances identifiant / FID."""

        ships_layer = self._getLiveLayer("ships")
        cetaceans_layer = self._getLiveLayer("cetaceans")
        collisions_layer = self._getLiveLayer("collisions")

        self.ship_fids = self._buildIndex(ships_layer, "entity_id")
        self.cetacean_fids = self._buildIndex(cetaceans_layer, "entity_id")
        self.collision_fids = self._buildIndex(collisions_layer, "event_id")

        self.entity_attribute_cache = {"ships": {}, "cetaceans": {}}
        self.entity_coordinate_cache = {"ships": {}, "cetaceans": {}}
        for role, layer in (
            ("ships", ships_layer),
            ("cetaceans", cetaceans_layer),
        ):
            if layer is None:
                continue
            fields = self.field_indexes.get(role)
            if fields is None:
                fields = {field.name(): i for i, field in enumerate(layer.fields())}
                self.field_indexes[role] = fields
            for feature in layer.getFeatures():
                identifier = str(feature["entity_id"] or "")
                if not identifier:
                    continue
                self.entity_attribute_cache[role][identifier] = {
                    name: feature[name] for name in fields
                }
                geometry = feature.geometry()
                if geometry and not geometry.isEmpty() and geometry.type() == 0:
                    point = geometry.asPoint()
                    self.entity_coordinate_cache[role][identifier] = (
                        point.x(),
                        point.y(),
                    )

    @staticmethod
    def _buildIndex(layer, field_name):
        if layer is None:
            return {}
        index = {}

        for feature in layer.getFeatures():
            identifier = feature[field_name]

            if identifier is not None:
                index[str(identifier)] = feature.id()

        return index

    # ---------------------------------------------------------
    # ROUTES
    # ---------------------------------------------------------

    def loadRoutes(self, routes):
        """
        Charge les routes prédéfinies.

        Format attendu :
        [
            {
                "id": "route_A",
                "name": "Route A",
                "coordinates": [
                    [-15.42, 28.13],
                    [-15.50, 28.20]
                ]
            }
        ]
        """

        if self._getLiveLayer("routes") is None:
            return

        # On peut relancer le serveur avec ou sans les trois détours.
        layer = self.routes_layer
        if layer.featureCount() > 0 or layer.subsetString():
            previous = layer.subsetString()
            self.showAllRoutes()
            current = {f["route_id"] for f in layer.getFeatures()}
            if current == {r["id"] for r in routes}:
                layer.setSubsetString(previous)
                return
            if not layer.dataProvider().deleteFeatures(list(layer.allFeatureIds())):
                raise RuntimeError("Impossible de remplacer les anciennes routes")

        features = []

        for route in routes:
            coordinates = route.get("coordinates", [])

            if len(coordinates) < 2:
                continue

            points = [
                QgsPointXY(
                    float(coordinate[0]),
                    float(coordinate[1]),
                )
                for coordinate in coordinates
            ]

            feature = QgsFeature(self.routes_layer.fields())

            feature.setAttribute("route_id", route["id"])
            feature.setAttribute("route_name", route.get("name", route["id"]))
            if self.routes_layer.fields().indexFromName("vessel_type") >= 0:
                feature.setAttribute("vessel_type", route.get("vessel_type"))

            feature.setGeometry(QgsGeometry.fromPolylineXY(points))

            features.append(feature)

        if features:
            success, _ = self.routes_layer.dataProvider().addFeatures(features)

            if not success:
                raise RuntimeError("Erreur lors du chargement des routes")

            self.routes_layer.updateExtents()

    def showRouteAlternative(self, route_key):
        """
        Affiche une route alternative si le snapshot Go contient son identifiant.

        Les identifiants attendus sont route_A / route_B / route_C (ou A / B / C).
        Le filtre sert uniquement à isoler le détour sur la carte.
        """
        if self._getLiveLayer("routes") is None:
            return False

        key = str(route_key).upper()
        candidates = {key, f"route_{key}", f"Route {key}"}
        match = None
        for feature in self.routes_layer.getFeatures():
            route_id = str(feature["route_id"] or "")
            route_name = str(feature["route_name"] or "")
            if route_id in candidates or route_name in candidates:
                match = route_id or route_name
                break

        if match is None:
            # Ne pas laisser un ancien filtre actif lorsqu'une route demandée
            # n'existe pas dans le snapshot courant.
            self.showAllRoutes()
            return False

        escaped = match.replace("'", "''")
        self.routes_layer.setSubsetString(
            f"\"route_id\" = '{escaped}' OR \"route_name\" = '{escaped}'"
        )
        self.routes_layer.triggerRepaint()
        return True

    def showAllRoutes(self):
        if self._getLiveLayer("routes") is not None:
            self.routes_layer.setSubsetString("")
            self.routes_layer.triggerRepaint()

    def clearCollisionLayer(self):
        """Vide uniquement les événements de collision, par exemple après restart."""
        if self._getLiveLayer("collisions") is None:
            self.collision_fids.clear()
            return
        fids = [feature.id() for feature in self.collisions_layer.getFeatures()]
        if fids and not self.collisions_layer.dataProvider().deleteFeatures(fids):
            raise RuntimeError("Impossible de vider la couche des collisions")
        self.collision_fids.clear()
        self.collisions_layer.updateExtents()
        self.collisions_layer.triggerRepaint()

    def countFatalCollisions(self):
        if self._getLiveLayer("collisions") is None:
            return 0
        return sum(
            1
            for feature in self.collisions_layer.getFeatures()
            if bool(feature["fatal"])
        )

    # ---------------------------------------------------------
    # ENTITES DYNAMIQUES
    # ---------------------------------------------------------

    @staticmethod
    def _getEntityLayer(entity):
        """Détermine la couche à partir du type d'entité."""

        entity_type = str(entity.get("entity_type", "")).lower()

        if entity_type.startswith("ship"):
            return "ships"

        if entity_type.startswith("cetacean"):
            return "cetaceans"

        raise ValueError(f"Type d'entité inconnu : {entity_type}")

    @staticmethod
    def _getPointGeometry(coordinates):
        """Construit une géométrie à partir de longitude / latitude."""

        longitude = float(coordinates["longitude"])
        latitude = float(coordinates["latitude"])

        return QgsGeometry.fromPointXY(QgsPointXY(longitude, latitude))

    def addOrUpdateEntities(self, entities):
        """
        Ajoute ou actualise les entités reçues de Go.

        Les features existantes sont conservées.
        """

        providers = {
            role: layer
            for role in ("ships", "cetaceans")
            if (layer := self._getLiveLayer(role)) is not None
        }
        if not providers:
            return

        indexes = {
            "ships": self.ship_fids,
            "cetaceans": self.cetacean_fids,
        }

        for role, layer in providers.items():
            if role not in self.field_indexes:
                self.field_indexes[role] = {
                    field.name(): field_index
                    for field_index, field in enumerate(layer.fields())
                }

        new_features = {
            "ships": [],
            "cetaceans": [],
        }

        new_ids = {
            "ships": [],
            "cetaceans": [],
        }

        geometry_changes = {
            "ships": {},
            "cetaceans": {},
        }

        attribute_changes = {
            "ships": {},
            "cetaceans": {},
        }
        geometry_cache_changes = {"ships": {}, "cetaceans": {}}
        attribute_cache_changes = {"ships": {}, "cetaceans": {}}

        for entity in entities:
            role = self._getEntityLayer(entity)
            if role not in providers:
                continue

            layer = providers[role]
            index = indexes[role]

            identifier = str(entity.get("id", entity.get("entity_id", "")))

            if not identifier:
                raise ValueError("Identifiant d'entité absent")

            geometry = self._getPointGeometry(entity["coordinates"])
            extra = entity.get("extra", {})

            values = {
                "entity_id": identifier,
                "entity_type": entity["entity_type"],
                "rotation": entity.get("rotation"),
                "speed": extra.get("speed"),
                "revision": entity.get("revision"),
            }

            if role == "ships":
                values["length"] = extra.get("length")
                values["vessel_type"] = extra.get(
                    "vessel_type",
                    entity.get("vessel_type"),
                )
            else:
                values["size"] = extra.get("size")
                values["alive"] = int(bool(extra.get("alive", True)))
                values["species"] = extra.get(
                    "species",
                    entity.get("species"),
                )

            if identifier in index:
                fid = index[identifier]
                coordinates_key = (
                    float(entity["coordinates"]["longitude"]),
                    float(entity["coordinates"]["latitude"]),
                )
                if (
                    self.entity_coordinate_cache[role].get(identifier)
                    != coordinates_key
                ):
                    geometry_changes[role][fid] = geometry
                    geometry_cache_changes[role][fid] = (identifier, coordinates_key)

                field_indexes = self.field_indexes[role]
                cached_values = self.entity_attribute_cache[role].get(identifier, {})
                changed_values = {
                    name: value
                    for name, value in values.items()
                    if name != "revision"
                    and name in field_indexes
                    and cached_values.get(name) != value
                }
                if changed_values:
                    attribute_changes[role][fid] = {
                        field_indexes[name]: value
                        for name, value in changed_values.items()
                    }
                    attribute_cache_changes[role][fid] = (identifier, changed_values)
            else:
                feature = QgsFeature(layer.fields())

                for name, value in values.items():
                    feature.setAttribute(name, value)

                feature.setGeometry(geometry)

                new_features[role].append(feature)
                new_ids[role].append(identifier)

        # Application des modifications aux features existantes
        for role, layer in providers.items():
            provider = layer.dataProvider()

            if geometry_changes[role]:
                success = provider.changeGeometryValues(geometry_changes[role])

                if not success:
                    raise RuntimeError(f"Erreur géométrique sur la couche {role}")
                for identifier, coordinates_key in geometry_cache_changes[
                    role
                ].values():
                    self.entity_coordinate_cache[role][identifier] = coordinates_key

            if attribute_changes[role]:
                success = provider.changeAttributeValues(attribute_changes[role])

                if not success:
                    raise RuntimeError(f"Erreur attributaire sur la couche {role}")
                for identifier, changed_values in attribute_cache_changes[
                    role
                ].values():
                    self.entity_attribute_cache[role].setdefault(identifier, {}).update(
                        changed_values
                    )

            # Ajout groupé des nouvelles features
            if new_features[role]:
                success, added_features = provider.addFeatures(new_features[role])

                if not success:
                    raise RuntimeError(f"Impossible d'ajouter des entités à {role}")

                for feature in added_features:
                    identifier = str(feature["entity_id"])
                    indexes[role][identifier] = feature.id()
                    self.entity_attribute_cache[role][identifier] = {
                        name: feature[name] for name in self.field_indexes[role]
                    }
                    geometry = feature.geometry()
                    point = geometry.asPoint()
                    self.entity_coordinate_cache[role][identifier] = (
                        point.x(),
                        point.y(),
                    )

            if new_features[role]:
                layer.updateExtents()
            if geometry_changes[role] or attribute_changes[role] or new_features[role]:
                layer.triggerRepaint()

    # ---------------------------------------------------------
    # SUPPRESSION D'ENTITES
    # ---------------------------------------------------------

    def deleteEntities(self, identifiers):
        """Supprime les entités indiquées dans les couches dynamiques."""

        for role, index in (
            ("ships", self.ship_fids),
            ("cetaceans", self.cetacean_fids),
        ):
            layer = self._getLiveLayer(role)
            if layer is None:
                continue
            fids = []

            for identifier in identifiers:
                entity_id = str(identifier)
                fid = index.pop(entity_id, None)
                self.entity_attribute_cache[role].pop(entity_id, None)
                self.entity_coordinate_cache[role].pop(entity_id, None)

                if fid is not None:
                    fids.append(fid)

            if fids:
                success = layer.dataProvider().deleteFeatures(fids)

                if not success:
                    raise RuntimeError(f"Erreur lors de la suppression dans {role}")

                layer.updateExtents()
                layer.triggerRepaint()

    # ---------------------------------------------------------
    # COLLISIONS
    # ---------------------------------------------------------

    def addCollisions(self, events):
        """Ajoute les événements de collision."""
        if self._getLiveLayer("collisions") is None:
            return

        features = []

        for event in events:
            identifier = str(event.get("event_id", event.get("id", "")))

            if not identifier:
                raise ValueError("Identifiant de collision absent")

            if identifier in self.collision_fids:
                continue

            feature = QgsFeature(self.collisions_layer.fields())

            feature.setAttribute("event_id", identifier)
            feature.setAttribute("ship_id", event.get("ship_id"))
            feature.setAttribute(
                "cetacean_id",
                event.get("cetacean_id"),
            )
            feature.setAttribute(
                "simulation_time",
                event.get("simulation_time"),
            )
            feature.setAttribute(
                "fatal",
                int(bool(event.get("fatal", False))),
            )

            feature.setGeometry(self._getPointGeometry(event["coordinates"]))

            features.append(feature)

        if features:
            success, added_features = self.collisions_layer.dataProvider().addFeatures(
                features
            )

            if not success:
                raise RuntimeError("Impossible d'ajouter les collisions")

            for feature in added_features:
                identifier = str(feature["event_id"])
                self.collision_fids[identifier] = feature.id()

            self.collisions_layer.updateExtents()
            self.collisions_layer.triggerRepaint()

    # ---------------------------------------------------------
    # SNAPSHOT ET LOTS DE MISE A JOUR
    # ---------------------------------------------------------

    def reconcileSnapshot(self, snapshot):
        """
        Réconcilie les entités QGIS avec un snapshot complet du moteur.

        Les entités absentes du snapshot sont supprimées.
        """
        if any(self._getLiveLayer(role) is None for role in self._ROLE_ATTRS):
            self.initializeLayers()

        entities = snapshot.get("entities", [])

        # Les routes dépendent du scénario choisi au démarrage.
        routes = snapshot.get("routes", [])
        if routes:
            self.loadRoutes(routes)

        expected_ids = {
            "ships": set(),
            "cetaceans": set(),
        }

        for entity in entities:
            role = self._getEntityLayer(entity)
            identifier = str(entity.get("id", entity.get("entity_id", "")))

            if identifier:
                expected_ids[role].add(identifier)

        obsolete_ids = (set(self.ship_fids) - expected_ids["ships"]) | (
            set(self.cetacean_fids) - expected_ids["cetaceans"]
        )

        if obsolete_ids:
            self.deleteEntities(obsolete_ids)

        self.addOrUpdateEntities(entities)

    def applyBatch(self, batch):
        """Applique un lot de changements aux couches QGIS."""

        snapshot = batch.get("snapshot")

        if snapshot is not None:
            self.reconcileSnapshot(snapshot)

        self.addOrUpdateEntities(batch.get("entities", []))

        self.deleteEntities(batch.get("deletions", []))

        self.addCollisions(batch.get("collisions", []))

    # ---------------------------------------------------------
    # REINITIALISATION
    # ---------------------------------------------------------

    def purgeSimulationLayers(self):
        """
        Vide les couches dynamiques.

        La couche des routes est conservée.
        """

        for role, index in (
            ("ships", self.ship_fids),
            ("cetaceans", self.cetacean_fids),
            ("collisions", self.collision_fids),
        ):
            layer = self._getLiveLayer(role)
            if layer is None:
                continue

            fids = [feature.id() for feature in layer.getFeatures()]

            if fids:
                success = layer.dataProvider().deleteFeatures(fids)

                if not success:
                    raise RuntimeError(f"Impossible de vider la couche {layer.name()}")

            index.clear()
            layer.updateExtents()

    def clear(self):
        """Réinitialise les index en mémoire du gestionnaire."""

        self.ship_fids.clear()
        self.cetacean_fids.clear()
        self.collision_fids.clear()

    def clearAllLayers(self):
        """Supprime toutes les features des quatre couches."""

        for role in self._ROLE_ATTRS:
            layer = self._getLiveLayer(role)
            if layer is None:
                continue

            feature_ids = [feature.id() for feature in layer.getFeatures()]

            if feature_ids:
                success = layer.dataProvider().deleteFeatures(feature_ids)

                if not success:
                    raise RuntimeError(f"Impossible de vider la couche {layer.name()}")

            layer.updateExtents()
            layer.triggerRepaint()

        # Reconstruction des index : ils seront désormais vides.
        self._rebuildIndexes()
