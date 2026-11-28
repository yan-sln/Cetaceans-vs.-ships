from qgis.core import (
    Qgis,
    QgsCoordinateTransform,
    QgsMessageLog,
    QgsProject,
    QgsRectangle,
)
from qgis.PyQt.QtCore import QObject, QTimer

from ..services.entity_updater import EntityUpdater
from ..services.server_manager import ServerManager


class SimulationController(QObject):
    """Coordonne le moteur, les données reçues et les couches QGIS."""

    def __init__(self, layer_manager, dock, iface, parent=None):
        super().__init__(parent)

        self.layer_manager = layer_manager
        self.dock = dock
        self.iface = iface

        self.server_manager = ServerManager(self)
        self.api_ready = False

        self.server_manager.processStarted.connect(self.handle_server_started)
        self.server_manager.processFinished.connect(self.handle_server_finished)
        self.server_manager.statusChanged.connect(self.dock.updateSimulationStatus)
        self.server_manager.standardOutputReceived.connect(self.log_server_output)

        self.server_manager.standardErrorReceived.connect(self.log_server_error)

        self.entity_updater = EntityUpdater()

        self.server_started = False

        self.refresh_timer = QTimer(self)
        self.refresh_timer.setInterval(100)
        self.refresh_timer.timeout.connect(self.flush_pending_updates)

        self.dock.serverStartRequested.connect(self.start_server)

        self.dock.startRequested.connect(self.start_simulation)

        self.dock.pauseRequested.connect(self.pause_simulation)

        self.dock.resumeRequested.connect(self.resume_simulation)

        self.dock.restartRequested.connect(self.restart_simulation)

    def initialize(self):
        """Aucune couche ni connexion créée au chargement du plugin."""
        pass

    def start_server(self):
        """Prépare les couches puis lance le processus Go."""
        if self.server_started:
            return

        layers = self.layer_manager.initializeLayers()
        self.dock.updateLayerStatus(layers)

        if not self.server_manager.start():
            self.dock.updateSimulationStatus("Impossible de démarrer le serveur Go")

    def handle_message(self, message):
        self.entity_updater.enqueue_message(message)

    def flush_pending_updates(self):
        if not self.entity_updater.has_pending_updates():
            return

        batch = self.entity_updater.take_pending_batch()
        self.layer_manager.applyBatch(batch)

    def start_simulation(self):
        if not self.server_started or not self.api_ready:
            return

    def pause_simulation(self):
        if not self.server_started or not self.api_ready:
            return

    def resume_simulation(self):
        if not self.server_started or not self.api_ready:
            return

    def restart_simulation(self):
        if not self.server_started or not self.api_ready:
            return

    def update_parameter(self, name, value):
        """Modification des paramètres disponible après intégration HTTP."""

        if not self.server_started or not self.api_ready:
            return

        # À connecter au HttpClient.
        pass

    def shutdown(self):
        self.refresh_timer.stop()
        self.server_manager.stop()
        self.entity_updater.clear()

        self.server_started = False
        self.api_ready = False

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

        # Ajouter une marge autour des entités.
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

    def handle_server_started(self):
        self.server_started = True
        self.api_ready = False

        self.dock.setServerStarted(True)
        self.dock.updateSimulationStatus("Processus Go démarré - API en attente")
        self.dock.setApiReady(False)

    def handle_server_finished(self, exit_code, exit_status):
        self.server_started = False
        self.api_ready = False

        self.dock.setServerStarted(False)
        self.dock.updateSimulationStatus(f"Serveur arrêté (code {exit_code})")
        self.dock.setApiReady(False)

    def log_server_output(self, message):
        """Transmet les messages normaux de Go au journal QGIS."""

        for line in message.splitlines():
            line = line.strip()

            if not line:
                continue

            QgsMessageLog.logMessage(
                line,
                "Cetaceans vs Ships - Go",
                Qgis.Info,
            )

    def log_server_error(self, message):
        """Transmet les erreurs Go au journal QGIS."""

        for line in message.splitlines():
            line = line.strip()

            if not line:
                continue

            QgsMessageLog.logMessage(
                line,
                "Cetaceans vs Ships - Go",
                Qgis.Warning,
            )
