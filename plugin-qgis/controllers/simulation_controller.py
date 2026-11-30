from qgis.core import (
    Qgis,
    QgsCoordinateTransform,
    QgsMessageLog,
    QgsProject,
    QgsRectangle,
)
from qgis.PyQt.QtCore import QObject, QTimer

from ..services.entity_updater import EntityUpdater
from ..services.http_client import HttpClient
from ..services.server_manager import ServerManager
from ..services.websocket_client import WebSocketClient


class SimulationController(QObject):
    """Coordonne le moteur, les communications et les couches QGIS."""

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
        self.refresh_timer.setInterval(100)
        self.refresh_timer.timeout.connect(self.flush_pending_updates)

        # Signaux de l'interface.
        self.dock.serverStartRequested.connect(self.start_server)
        self.dock.startRequested.connect(self.start_simulation)
        self.dock.pauseRequested.connect(self.pause_simulation)
        self.dock.resumeRequested.connect(self.resume_simulation)
        self.dock.restartRequested.connect(self.restart_simulation)

    def initialize(self):
        """Aucune connexion ni couche créée au chargement du plugin."""
        pass

    # ---------------------------------------------------------
    # PROCESSUS GO
    # ---------------------------------------------------------

    def start_server(self):
        """Prépare les couches puis lance Go."""

        if self.server_started:
            return

        try:
            layers = self.layer_manager.initializeLayers()
            self.dock.updateLayerStatus(layers)

        except Exception as error:
            self.dock.updateSimulationStatus(
                f"Erreur d'initialisation des couches : {error}"
            )
            return

        if not self.server_manager.start():
            self.dock.updateSimulationStatus("Impossible de démarrer le serveur Go")

    def handle_server_started(self):
        self.server_started = True
        self.api_ready = False
        self.health_request_pending = False

        self.dock.setServerStarted(True)
        self.dock.setApiReady(False)
        self.dock.updateSimulationStatus("Processus Go démarré - API en attente")

        # Premier contrôle immédiat, puis toutes les 2 secondes.
        self.health_timer.start()
        QTimer.singleShot(0, self.check_api_health)

    def handle_server_finished(self, exit_code, exit_status):
        self.health_timer.stop()

        self.websocket_client.disconnect_from_server()
        self.refresh_timer.stop()

        self.server_started = False
        self.api_ready = False
        self.health_request_pending = False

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

    def handle_command_success(self, path, data):
        """Traite la confirmation d'une commande REST."""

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
            self.update_simulation_state("ready", 0)

    def handle_request_error(self, path, message):
        """Traite les erreurs HTTP."""

        if path == "/health":
            self.health_request_pending = False

            # Pendant le démarrage, on attend simplement le serveur.
            if not self.api_ready:
                return

            self.api_ready = False
            self.dock.setApiReady(False)
            self.dock.updateSimulationStatus(
                "API Go indisponible - nouvelle tentative..."
            )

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

    def update_simulation_state(self, state, simulation_time=None):
        labels = {
            "ready": "Simulation prête",
            "running": "Simulation en cours",
            "paused": "Simulation en pause",
            "stopped": "Simulation arrêtée",
            "finished": "Simulation terminée",
        }

        message = labels.get(
            state,
            f"État de la simulation : {state}",
        )

        if simulation_time is not None:
            message += f" | Temps : {simulation_time:.1f} s"

        self.dock.updateSimulationState(state, message)

    # ---------------------------------------------------------
    # RECEPTION DES DONNEES
    # ---------------------------------------------------------

    def handle_message(self, message):
        self.entity_updater.enqueue_message(message)

    def flush_pending_updates(self):
        if not self.entity_updater.has_pending_updates():
            return

        batch = self.entity_updater.get_pending_batch()

        try:
            self.layer_manager.applyBatch(batch)
            # Les données ne sont appliquées qu'après une application réussie.
            self.entity_updater.acknowledge_batch()
        except Exception as error:
            # Le lot reste en attente et sera retenté au prochain tick.
            self.log_error(f"Erreur de mise à jour des couches : {error}")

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
        self.health_timer.stop()
        self.websocket_client.disconnect_from_server()
        self.refresh_timer.stop()

        self.server_manager.stop()
        self.entity_updater.clear()

        self.server_started = False
        self.api_ready = False
        self.health_request_pending = False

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
            if layer is None or not layer.isValid():
                continue

            if layer.featureCount() == 0:
                continue

            transform = QgsCoordinateTransform(
                layer.crs(),
                destination_crs,
                transform_context,
            )

            layer_extent = transform.transformBoundingBox(layer.extent())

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
        QgsMessageLog.logMessage(
            "Connexion WebSocket établie", "Cetaceans vs Ships", Qgis.Info
        )

        # Le snapshot initial va arriver automatiquement.
        # On démarre le rafraîchissement QGIS.
        self.refresh_timer.start()

    def handle_websocket_disconnected(self):
        QgsMessageLog.logMessage(
            "Connexion WebSocket interrompue", "Cetaceans vs Ships", Qgis.Warning
        )

    def handle_websocket_message(self, message):
        """
        Réception des messages du serveur Go.
        """
        message_type = message.get("type")

        if message_type == "snapshot":
            self.handle_message(message)

        elif message_type in ("entity_updates", "entity_delete", "collision"):
            self.handle_message(message)

        elif message_type == "simulation_status":
            state = message.get("state")
            simulation_time = message.get("simulation_time")

            self.update_simulation_state(state, simulation_time)

        else:
            QgsMessageLog.logMessage(
                f"Type WebSocket inconnu : {message_type}",
                "Cetaceans vs Ships",
                Qgis.Warning,
            )

    def log_websocket_error(self, message):
        QgsMessageLog.logMessage(message, "Cetaceans vs Ships", Qgis.Warning)
