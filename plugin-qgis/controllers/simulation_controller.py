import time

from qgis.core import (
    Qgis,
    QgsCoordinateTransform,
    QgsMessageLog,
    QgsProject,
    QgsRectangle,
)
from qgis.PyQt.QtCore import QObject, QTimer
from qgis.PyQt.QtWidgets import QMessageBox

from ..services.entity_updater import EntityUpdater
from ..services.http_client import HttpClient
from ..services.server_manager import ServerManager
from ..services.symbology_manager import update_cetacean_symbology_for_scale
from ..services.websocket_client import WebSocketClient


class SimulationController(QObject):
    """Coordonne le moteur, les communications et les couches QGIS."""

    REFRESH_INTERVAL_MS = 50
    DRAWING_RETRY_INTERVAL_MS = 20

    def __init__(self, layer_manager, dock, iface, parent=None):
        super().__init__(parent)

        self.layer_manager = layer_manager
        self.dock = dock
        self.iface = iface

        # Gestion du processus Go.
        self.server_manager = ServerManager(self)

        # Communication REST.
        self.http_client = HttpClient(parent=self)

        self.server_started = False
        self.api_ready = False
        self.health_request_pending = False

        # Temps réel écoulé pendant les périodes où le moteur tourne.
        self.real_elapsed_seconds = 0.0
        self.running_since = None
        self.current_state = "ready"
        self.last_simulation_time = 0.0
        self.last_snapshot_time = None
        self.confirmed_ship_speed = None
        self.pending_ship_speed = None
        self.wanted_ship_speed = None
        self.confirmed_steps_per_second = 10.0
        self.pending_steps_per_second = None
        self.has_server_statistics = False

        # Communication WebSocket.
        self.websocket_client = WebSocketClient(self)

        self.websocket_client.connected.connect(self.handle_websocket_connected)

        self.websocket_client.disconnected.connect(self.handle_websocket_disconnected)

        self.websocket_client.messageReceived.connect(self.handle_websocket_message)

        self.websocket_client.errorOccurred.connect(self.log_websocket_error)

        # Réception des événements WebSocket.
        self.entity_updater = EntityUpdater()

        # Signaux du processus Go.
        self.server_manager.processStarted.connect(self.handle_server_started)
        self.server_manager.processFinished.connect(self.handle_server_finished)
        self.server_manager.statusChanged.connect(self.dock.updateSimulationStatus)
        self.server_manager.standardOutputReceived.connect(self.log_server_output)
        self.server_manager.standardErrorReceived.connect(self.log_server_error)

        # Signaux REST.
        self.http_client.healthReceived.connect(self.handle_health_response)
        self.http_client.commandSucceeded.connect(self.handle_command_success)
        self.http_client.requestFailed.connect(self.handle_request_error)

        # Vérification périodique de l'API.
        self.health_timer = QTimer(self)
        self.health_timer.setInterval(2000)
        self.health_timer.timeout.connect(self.check_api_health)

        # Actualisation des données QGIS.
        self.refresh_timer = QTimer(self)
        self.refresh_timer.setSingleShot(True)
        self.refresh_timer.setInterval(self.REFRESH_INTERVAL_MS)
        self.refresh_timer.timeout.connect(self.flush_pending_updates)

        self.clock_timer = QTimer(self)
        self.clock_timer.setInterval(1000)
        self.clock_timer.timeout.connect(self.update_runtime_clock)
        self.clock_timer.start()

        # Signaux de l'interface.
        self.dock.serverToggleRequested.connect(self.toggle_server)
        self.dock.startRequested.connect(self.start_simulation)
        self.dock.pauseRequested.connect(self.pause_simulation)
        self.dock.resumeRequested.connect(self.resume_simulation)
        self.dock.restartRequested.connect(self.restart_simulation)
        self.dock.simulationSpeedChanged.connect(self.change_simulation_speed)
        self.dock.speedChanged.connect(self.change_ship_speed)
        self.dock.routeSelected.connect(self.select_route_for_display)

        canvas = self.iface.mapCanvas() if self.iface is not None else None
        if canvas is not None:
            canvas.scaleChanged.connect(self.update_cetacean_symbology_scale)

    def initialize(self):
        """Aucune connexion ni couche créée au chargement du plugin."""
        pass

    # ---------------------------------------------------------
    # PROCESSUS GO
    # ---------------------------------------------------------

    def toggle_server(self):
        if not self.server_started:
            self.start_server()
            return

        if self.current_state in ("running", "paused"):
            buttons = QMessageBox.StandardButton
            answer = QMessageBox.question(
                self.dock,
                "Arrêter le serveur ?",
                "La simulation en cours sera perdue. Continuer ?",
                buttons.Yes | buttons.No,
                buttons.No,
            )
            if answer != buttons.Yes:
                return

        # Seul le signal processFinished déverrouille le choix de durée.
        if not self.server_manager.stop() and self.server_started:
            self.dock.updateSimulationStatus("Échec de l’arrêt du serveur")

    def start_server(self):
        """Prépare les couches puis lance Go."""

        if self.server_started:
            return

        try:
            layers = self.layer_manager.initializeLayers()
            self.dock.updateLayerStatus(layers)
            self.update_entity_counts()
            canvas = self.iface.mapCanvas() if self.iface is not None else None
            if canvas is not None:
                self.update_cetacean_symbology_scale(canvas.scale())

        except Exception as error:
            self.dock.updateSimulationStatus(
                f"Erreur d'initialisation des couches : {error}"
            )
            return

        days = self.dock.duration_combo.currentData()
        traffic = self.dock.traffic_combo.currentData()
        cetaceans = self.dock.cetacean_combo.currentData()
        refresh_ms = self.dock.refresh_combo.currentData()
        if not self.server_manager.start(
            days=days, traffic=traffic, cetaceans=cetaceans, refresh_ms=refresh_ms,
            variants=self.dock.variants_box.isChecked(),
            seed=self.dock.seed_input.value(),
        ):
            self.dock.updateSimulationStatus("Impossible de démarrer le serveur Go")

    def handle_server_started(self):
        self.server_started = True
        self.api_ready = False
        self.health_request_pending = False

        self.dock.setServerStarted(True)
        self.dock.setApiReady(False)
        self.dock.updateSimulationStatus("Processus Go démarré - API en attente")
        self.dock.updateStatistics(0, 0)
        self.current_state = "ready"
        self.last_simulation_time = 0.0
        self.last_snapshot_time = None
        self.has_server_statistics = False
        self._reset_runtime_clock()
        self.layer_manager.clearCollisionLayer()
        self.confirmed_steps_per_second = 10.0
        self.pending_steps_per_second = None
        self.dock.setSimulationSpeed(10.0)
        self._reset_ship_speed_state()

        # Premier contrôle immédiat, puis toutes les 2 secondes.
        self.health_timer.start()
        QTimer.singleShot(0, self.check_api_health)

    def handle_server_finished(self, exit_code, exit_status):
        self.health_timer.stop()
        self._stop_runtime_clock()

        self.websocket_client.disconnect_from_server()
        self.refresh_timer.stop()

        self.server_started = False
        self.api_ready = False
        self.health_request_pending = False
        self._reset_ship_speed_state()

        self.entity_updater.clear()
        self.layer_manager.showAllRoutes()
        self.dock.setServerStarted(False)
        self.dock.setApiReady(False)
        self.dock.updateSimulationStatus(f"Serveur arrêté (code {exit_code})")

    # ---------------------------------------------------------
    # COMMUNICATION REST
    # ---------------------------------------------------------

    def check_api_health(self):
        """Vérifie que l'API Go répond."""

        if not self.server_started:
            return

        if self.health_request_pending:
            return

        self.health_request_pending = True
        self.http_client.get_health()

    def handle_health_response(self, data):
        if not self.server_started:
            return
        self.health_request_pending = False

        if data.get("status") != "ready":
            return

        if not self.api_ready:
            self.api_ready = True

            self.dock.setApiReady(True)

            self.log_info("API Go disponible")

        if (
            not self.websocket_client.is_connected
            and not self.websocket_client.is_connecting
        ):
            self.websocket_client.connect_to_server()

        state = data.get("simulation_state", "ready")
        simulation_time = data.get("simulation_time", 0)

        self.update_simulation_state(
            state,
            simulation_time,
        )

        self._sync_confirmed_ship_speed(
            data.get("ship_speed_limit_kn"),
            "dans /health",
        )

        sps = data.get("steps_per_second")
        if sps is not None and self.pending_steps_per_second is None:
            try:
                parsed_sps = float(sps)
                if abs(parsed_sps - self.confirmed_steps_per_second) > 1e-6:
                    self.confirmed_steps_per_second = parsed_sps
                    self.dock.setSimulationSpeed(self.confirmed_steps_per_second)
            except (TypeError, ValueError):
                self.log_error("Valeur steps_per_second invalide dans /health")

    def handle_command_success(self, path, data):
        """Traite la confirmation d'une commande REST."""

        if not self.server_started:
            return
        message = data.get("message", "Commande exécutée")

        self.log_info(f"{path} : {message}")

        # Mise à jour immédiate de l'interface après confirmation.
        if path == "/simulation/start":
            self.update_simulation_state("running")

        elif path == "/simulation/pause":
            self.update_simulation_state("paused")

        elif path == "/simulation/resume":
            self.update_simulation_state("running")

        elif path == "/simulation/restart":
            # Les collisions sont des  événements ponctuels:
            # ils ne sont pas suivis par le server, on les nettoie
            self.layer_manager.clearCollisionLayer()
            self.entity_updater.clear_pending_collisions()
            self._reset_runtime_clock()
            self.has_server_statistics = False
            self.dock.updateStatistics(0, 0)
            self.update_simulation_state("ready")

        elif path == "/simulation/parameters/ship_speed":
            if self.pending_ship_speed is not None:
                self.confirmed_ship_speed = self.pending_ship_speed
                self.pending_ship_speed = None
                if (
                    self.wanted_ship_speed is not None
                    and abs(self.wanted_ship_speed - self.confirmed_ship_speed) > 1e-6
                ):
                    self.dock.setSpeedPending(self.wanted_ship_speed)
                    self._send_wanted_ship_speed()
                else:
                    self.wanted_ship_speed = None
                    self.dock.setSpeedLimit(self.confirmed_ship_speed)

        elif path == "/simulation/parameters/steps_per_second":
            if self.pending_steps_per_second is not None:
                self.confirmed_steps_per_second = self.pending_steps_per_second
                self.pending_steps_per_second = None
                self.dock.setSimulationSpeed(self.confirmed_steps_per_second)

    def handle_request_error(self, path, message):
        """Traite les erreurs HTTP."""

        if path == "/health":
            self.health_request_pending = False

            # Pendant le démarrage, on attend simplement le serveur.
            if not self.api_ready:
                return

            self.api_ready = False
            self._reset_ship_speed_state()
            self.dock.setApiReady(False)
            self.dock.updateSimulationStatus(
                "API Go indisponible - nouvelle tentative..."
            )

        if path == "/simulation/parameters/ship_speed":
            self.pending_ship_speed = None
            self.wanted_ship_speed = None
            self.dock.setSpeedLimit(self.confirmed_ship_speed)
            self.dock.setSpeedError(message)

        if path == "/simulation/parameters/steps_per_second":
            self.pending_steps_per_second = None
            self.dock.setSimulationSpeed(self.confirmed_steps_per_second)
            self.dock.setSimulationSpeedError(message)

        self.log_error(f"Erreur REST {path} : {message}")

    def start_simulation(self):
        if self.server_started and self.api_ready:
            self.http_client.start()

    def pause_simulation(self):
        if self.server_started and self.api_ready:
            self.http_client.pause()

    def resume_simulation(self):
        if self.server_started and self.api_ready:
            self.http_client.resume()

    def restart_simulation(self):
        if self.server_started and self.api_ready:
            self.http_client.restart()

    def update_parameter(self, name, value):
        """Envoie un paramètre au moteur Go."""

        if not self.server_started or not self.api_ready:
            return

        self.http_client.set_parameter(name, value)

    # ---------------------------------------------------------
    # ETAT DE LA SIMULATION
    # ---------------------------------------------------------

    @staticmethod
    def format_simulated_time(seconds):
        """Le serveur exprime le temps simulé en secondes (un pas = 60 s)."""
        total = max(0, int(float(seconds or 0)))
        days, remainder = divmod(total, 86400)
        if days:
            hours, remainder = divmod(remainder, 3600)
            minutes = remainder // 60
            return f"{days} j {hours:02d} h {minutes:02d} min"
        hours, remainder = divmod(total, 3600)
        minutes, seconds_left = divmod(remainder, 60)
        if hours:
            return f"{hours:02d} h {minutes:02d} min"
        if minutes:
            return f"{minutes:02d} min {seconds_left:02d} s"
        return f"{seconds_left} s"

    def _stop_runtime_clock(self):
        if self.running_since is not None:
            self.real_elapsed_seconds += max(0.0, time.monotonic() - self.running_since)
            self.running_since = None
        self.update_runtime_clock()

    def _reset_runtime_clock(self):
        self.real_elapsed_seconds = 0.0
        self.running_since = None
        self.update_runtime_clock()

    def update_runtime_clock(self):
        elapsed = self.real_elapsed_seconds
        if self.running_since is not None:
            elapsed += max(0.0, time.monotonic() - self.running_since)
        self.dock.updateTimes(
            elapsed,
            self.format_simulated_time(self.last_simulation_time),
            self.last_simulation_time,
        )

    def update_simulation_state(self, state, simulation_time=None):
        state = state or self.current_state
        if state == "running":
            if self.running_since is None:
                self.running_since = time.monotonic()
        else:
            self._stop_runtime_clock()

        self.current_state = state
        if simulation_time is not None:
            self.last_simulation_time = float(simulation_time)

        labels = {
            "ready": "Simulation prête",
            "running": "Simulation en cours",
            "paused": "Simulation en pause",
            "stopped": "Simulation arrêtée",
            "finished": "Simulation terminée",
        }
        message = labels.get(state, f"État de la simulation : {state}")
        self.dock.updateSimulationState(state, message)
        self.update_runtime_clock()

    def update_statistics(self, statistics):
        if not isinstance(statistics, dict):
            return
        total = statistics.get("total", {})
        if isinstance(total, dict):
            self.dock.updateStatistics(
                total.get("collisions", 0),
                total.get("deaths", 0),
                total.get("expected_collisions"),
                total.get("expected_deaths"),
            )
            self.has_server_statistics = True

        self._sync_confirmed_ship_speed(statistics.get("ship_speed_limit_kn"))

        sps = statistics.get("steps_per_second")
        if sps is not None and self.pending_steps_per_second is None:
            try:
                parsed_sps = float(sps)
                if abs(parsed_sps - self.confirmed_steps_per_second) > 1e-6:
                    self.confirmed_steps_per_second = parsed_sps
                    self.dock.setSimulationSpeed(self.confirmed_steps_per_second)
            except (TypeError, ValueError):
                self.log_error("Valeur steps_per_second invalide")

    def change_simulation_speed(self, steps_per_second):
        if not self.server_started or not self.api_ready:
            self.dock.setSimulationSpeed(self.confirmed_steps_per_second)
            return
        if self.pending_steps_per_second is not None:
            return
        if abs(float(steps_per_second) - self.confirmed_steps_per_second) < 1e-6:
            self.dock.setSimulationSpeed(self.confirmed_steps_per_second)
            return
        self.pending_steps_per_second = float(steps_per_second)
        self.dock.setSimulationSpeedPending(self.pending_steps_per_second)
        self.update_parameter("steps_per_second", self.pending_steps_per_second)

    def _reset_ship_speed_state(self):
        self.confirmed_ship_speed = None
        self.pending_ship_speed = None
        self.wanted_ship_speed = None
        self.dock.setSpeedLimit(None)

    def _sync_confirmed_ship_speed(self, raw_value, source=""):
        if raw_value is None or self.pending_ship_speed is not None:
            return
        try:
            parsed = float(raw_value)
        except (TypeError, ValueError):
            suffix = f" {source}" if source else ""
            self.log_error(f"Valeur ship_speed_limit_kn invalide{suffix}")
            return
        if (
            self.confirmed_ship_speed is None
            or abs(parsed - self.confirmed_ship_speed) > 1e-6
        ):
            self.confirmed_ship_speed = parsed
            self.dock.setSpeedLimit(self.confirmed_ship_speed)

    def _send_wanted_ship_speed(self):
        if self.wanted_ship_speed is None:
            return
        self.pending_ship_speed = self.wanted_ship_speed
        self.update_parameter("ship_speed", self.pending_ship_speed)

    def change_ship_speed(self, speed_knots):
        target = float(speed_knots)
        if not self.server_started or not self.api_ready:
            self.dock.setSpeedLimit(self.confirmed_ship_speed)
            return
        if (
            self.pending_ship_speed is None
            and self.confirmed_ship_speed is not None
            and abs(target - self.confirmed_ship_speed) < 1e-6
        ):
            self.dock.setSpeedLimit(self.confirmed_ship_speed)
            return
        self.wanted_ship_speed = target
        self.dock.setSpeedPending(target)
        if self.pending_ship_speed is None:
            self._send_wanted_ship_speed()

    def update_cetacean_symbology_scale(self, map_scale):
        """Bascule les cétacés entre points colorés (dézoomé) et PNG (zoomé)."""
        try:
            update_cetacean_symbology_for_scale(
                self.layer_manager.cetaceans_layer,
                float(map_scale),
            )
        except (TypeError, ValueError, RuntimeError):
            pass

    def select_route_for_display(self, route_key):
        try:
            self.layer_manager.showAllRoutes()
            if not route_key:
                self.dock.setRouteMessage("Toutes les routes sont affichées")
                return
            visible = self.layer_manager.showRouteAlternative(route_key)
        except Exception as error:
            self.log_error(f"Impossible d'afficher la route {route_key} : {error}")
            return

        if visible:
            self.dock.setRouteMessage(f"Affichage de la route {route_key}")
        else:
            self.dock.setRouteMessage(
                f"Route {route_key} absente du snapshot Go "
                "(identifiants A/B/C attendus)"
            )

    def handle_message(self, message):
        """Transmet le message reçu à l'agrégateur de mises à jour."""
        self.entity_updater.enqueue_message(message)

    def flush_pending_updates(self):
        """Applique les mises à jour en attente aux couches QGIS."""
        next_interval = self.dock.refresh_combo.currentData()
        try:
            if not self.entity_updater.has_pending_updates():
                return

            canvas = self.iface.mapCanvas() if self.iface is not None else None
            if (
                canvas is not None
                and canvas.isDrawing()
                and self.entity_updater.pending_snapshot is None
            ):
                next_interval = self.DRAWING_RETRY_INTERVAL_MS
                return

            batch = self.entity_updater.get_pending_batch()

            try:
                self.layer_manager.applyBatch(batch)

                # Les données ne sont appliquées qu'après une application réussie.
                self.entity_updater.acknowledge_batch()
                self.update_entity_counts()
                if not self.has_server_statistics:
                    collisions_layer = self.layer_manager.collisions_layer
                    collision_count = (
                        collisions_layer.featureCount()
                        if self.layer_manager.isLayerValid(collisions_layer)
                        else 0
                    )
                    self.dock.updateStatistics(
                        collision_count,
                        self.layer_manager.countFatalCollisions(),
                    )
            except Exception as error:
                # Le lot reste en attente et sera retenté au prochain tick.
                self.log_error(f"Erreur de mise à jour des couches : {error}")
        finally:
            if self.websocket_client.is_connected:
                self.refresh_timer.start(next_interval)

    def update_entity_counts(self):
        """Lit les compteurs des couches mémoire après une mise à jour."""
        layers = self.layer_manager.getLayers()
        counts = {
            name: layer.featureCount()
            for name, layer in layers.items()
            if self.layer_manager.isLayerValid(layer)
        }
        self.dock.updateLayerStatus(layers)
        self.dock.updateEntityCounts(counts)

    # ---------------------------------------------------------
    # JOURNAL QGIS
    # ---------------------------------------------------------

    def log_info(self, message):
        QgsMessageLog.logMessage(
            message,
            "Cetaceans vs Ships",
            Qgis.Info,
        )

    def log_error(self, message):
        QgsMessageLog.logMessage(
            message,
            "Cetaceans vs Ships",
            Qgis.Warning,
        )

    def log_server_output(self, message):
        for line in message.splitlines():
            line = line.strip()

            if line:
                QgsMessageLog.logMessage(
                    line,
                    "Cetaceans vs Ships - Go",
                    Qgis.Info,
                )

    def log_server_error(self, message):
        for line in message.splitlines():
            line = line.strip()

            if line:
                QgsMessageLog.logMessage(
                    line,
                    "Cetaceans vs Ships - Go",
                    Qgis.Warning,
                )

    # ---------------------------------------------------------
    # FERMETURE
    # ---------------------------------------------------------

    def shutdown(self):
        canvas = self.iface.mapCanvas() if self.iface is not None else None
        if canvas is not None:
            try:
                canvas.scaleChanged.disconnect(self.update_cetacean_symbology_scale)
            except (TypeError, RuntimeError):
                pass
        self.health_timer.stop()
        self.clock_timer.stop()
        self._stop_runtime_clock()
        self.websocket_client.disconnect_from_server()
        self.refresh_timer.stop()

        self.server_manager.stop()
        self.entity_updater.clear()

        self.server_started = False
        self.api_ready = False
        self.health_request_pending = False
        self._reset_ship_speed_state()

    # ---------------------------------------------------------
    # ZOOM QGIS
    # ---------------------------------------------------------

    def zoom_to_entities(self):
        """Centre la carte sur les couches des entités."""

        canvas = self.iface.mapCanvas()
        project = QgsProject.instance()

        layers = (
            self.layer_manager.ships_layer,
            self.layer_manager.cetaceans_layer,
        )

        destination_crs = canvas.mapSettings().destinationCrs()
        transform_context = project.transformContext()

        combined_extent = None

        for layer in layers:
            if not self.layer_manager.isLayerValid(layer):
                continue

            layer_extent = layer.extent()

            if layer_extent.isEmpty():
                continue

            transform = QgsCoordinateTransform(
                layer.crs(),
                destination_crs,
                transform_context,
            )

            layer_extent = transform.transformBoundingBox(layer_extent)

            if combined_extent is None:
                combined_extent = QgsRectangle(layer_extent)
            else:
                combined_extent.combineExtentWith(layer_extent)

        if combined_extent is None:
            return

        width = max(combined_extent.width(), 0.02)
        height = max(combined_extent.height(), 0.02)

        margin_x = width * 0.25
        margin_y = height * 0.25

        extent = QgsRectangle(
            combined_extent.xMinimum() - margin_x,
            combined_extent.yMinimum() - margin_y,
            combined_extent.xMaximum() + margin_x,
            combined_extent.yMaximum() + margin_y,
        )

        canvas.setExtent(extent)
        canvas.refresh()

    def handle_websocket_connected(self):
        if not self.server_started:
            return
        QgsMessageLog.logMessage(
            "Connexion WebSocket établie", "Cetaceans vs Ships", Qgis.Info
        )

        # Le snapshot initial va arriver automatiquement.
        # On démarre le rafraîchissement QGIS.
        self.refresh_timer.start(self.dock.refresh_combo.currentData())

    def handle_websocket_disconnected(self):
        QgsMessageLog.logMessage(
            "Connexion WebSocket interrompue", "Cetaceans vs Ships", Qgis.Warning
        )

    def handle_websocket_message(self, message):
        """Traite les messages du contrat WebSocket du serveur Go."""
        if not self.server_started:
            return
        message_type = message.get("type")

        if message_type == "snapshot":
            simulation_time = float(message.get("simulation_time", 0) or 0)
            if (
                self.last_snapshot_time is not None
                and simulation_time < self.last_snapshot_time
            ):
                self.layer_manager.clearCollisionLayer()
                self.entity_updater.clear_pending_collisions()
                self.dock.updateStatistics(0, 0)
                self.has_server_statistics = False
                self._reset_runtime_clock()

            self.last_snapshot_time = simulation_time

            self.update_simulation_state(
                message.get("state", "ready"),
                simulation_time,
            )

            self.handle_message(message)

            # Application du snapshot avant le zoom initial.
            self.flush_pending_updates()
            self.zoom_to_entities()

        elif message_type in ("entity_updates", "entity_delete", "collision"):
            self.handle_message(message)

        elif message_type == "simulation_status":
            self.update_simulation_state(
                message.get("state"),
                message.get("simulation_time"),
            )
            self.update_statistics(message.get("statistics", {}))

        else:
            QgsMessageLog.logMessage(
                f"Type WebSocket inconnu : {message_type}",
                "Cetaceans vs Ships",
                Qgis.Warning,
            )

    def log_websocket_error(self, message):
        QgsMessageLog.logMessage(message, "Cetaceans vs Ships", Qgis.Warning)
