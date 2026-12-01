from qgis.PyQt.QtCore import Qt, pyqtSignal
from qgis.PyQt.QtWidgets import (
    QDockWidget,
    QGroupBox,
    QHBoxLayout,
    QLabel,
    QPushButton,
    QSlider,
    QVBoxLayout,
    QWidget,
)


class SimulationDock(QDockWidget):
    """Panneau compact de pilotage de la simulation."""

    serverStartRequested = pyqtSignal()
    startRequested = pyqtSignal()
    pauseRequested = pyqtSignal()
    resumeRequested = pyqtSignal()
    restartRequested = pyqtSignal()
    speedChanged = pyqtSignal(float)
    routeSelected = pyqtSignal(str)

    def __init__(self, parent=None):
        super().__init__("Cetaceans vs Ships", parent)
        self.setObjectName("CetaceansVsShipsDock")

        self.container = QWidget(self)
        self.layout = QVBoxLayout(self.container)
        self.layout.setContentsMargins(8, 8, 8, 8)
        self.layout.setSpacing(7)

        self.title_label = QLabel("<b>Cetaceans vs Ships</b>")
        self.status_label = QLabel("Plugin chargé")
        self.simulation_status_label = QLabel("Serveur non démarré")

        # Serveur
        server_row = QHBoxLayout()
        self.server_label = QLabel("Serveur : arrêté")
        self.server_button = QPushButton("Démarrer le serveur")
        self.server_button.clicked.connect(self.serverStartRequested.emit)
        server_row.addWidget(self.server_label, 1)
        server_row.addWidget(self.server_button)

        # Temps et indicateurs
        metrics = QGroupBox("Suivi")
        metrics_layout = QVBoxLayout(metrics)
        self.real_time_label = QLabel("Temps d'exécution : 0 s")
        self.simulated_time_label = QLabel("Temps simulé : 0 s")
        counters = QHBoxLayout()
        self.collisions_label = QLabel("Collisions : 0")
        self.deaths_label = QLabel("Mortalité : 0")
        self.expected_label = QLabel("Valeurs attendues : —")
        counters.addWidget(self.collisions_label)
        counters.addWidget(self.deaths_label)
        metrics_layout.addWidget(self.real_time_label)
        metrics_layout.addWidget(self.simulated_time_label)
        metrics_layout.addLayout(counters)
        metrics_layout.addWidget(self.expected_label)

        # Contrôles de simulation
        controls = QGroupBox("Simulation")
        controls_layout = QHBoxLayout(controls)
        self.start_button = QPushButton("Démarrer")
        self.pause_button = QPushButton("Pause")
        self.resume_button = QPushButton("Reprendre")
        self.restart_button = QPushButton("Réinitialiser")
        for button in (
            self.start_button,
            self.pause_button,
            self.resume_button,
            self.restart_button,
        ):
            controls_layout.addWidget(button)

        self.start_button.clicked.connect(self.startRequested.emit)
        self.pause_button.clicked.connect(self.pauseRequested.emit)
        self.resume_button.clicked.connect(self.resumeRequested.emit)
        self.restart_button.clicked.connect(self.restartRequested.emit)
        controls.setEnabled(False)
        self.controls_group = controls

        # Vitesse maximale des navires : 0 signifie aucune limite.
        speed_group = QGroupBox("Vitesse maximale des navires")
        speed_layout = QVBoxLayout(speed_group)
        speed_row = QHBoxLayout()
        self.speed_slider = QSlider(Qt.Orientation.Horizontal)
        self.speed_slider.setRange(0, 300)  # 0 à 30 nœuds, pas de 0,1
        self.speed_slider.setSingleStep(1)
        self.speed_slider.setPageStep(10)
        self.speed_value_label = QLabel("Aucune limite")
        self.speed_value_label.setMinimumWidth(95)
        speed_row.addWidget(self.speed_slider, 1)
        speed_row.addWidget(self.speed_value_label)
        self.speed_state_label = QLabel("Valeur confirmée par le serveur")
        speed_layout.addLayout(speed_row)
        speed_layout.addWidget(self.speed_state_label)
        self.speed_slider.valueChanged.connect(self._display_speed_preview)
        self.speed_slider.sliderReleased.connect(self._emit_speed)
        self.speed_group = speed_group
        speed_group.setEnabled(False)

        # Sélection visuelle des routes alternatives.
        routes_group = QGroupBox("Routes secondaires")
        routes_layout = QHBoxLayout(routes_group)
        self.route_buttons = {}
        for route in ("A", "B", "C"):
            button = QPushButton(f"Route {route}")
            button.setCheckable(True)
            button.clicked.connect(
                lambda checked, key=route: self._select_route(key, checked)
            )
            routes_layout.addWidget(button)
            self.route_buttons[route] = button
        routes_group.setEnabled(False)
        self.routes_group = routes_group

        # État des couches sous forme compacte.
        self.layers_label = QLabel("Couches QGIS : non initialisées")
        self.layers_label.setWordWrap(True)
        self.entity_counts_label = QLabel("Entités : —")
        self.entity_counts_label.setWordWrap(True)

        self.layout.addWidget(self.title_label)
        self.layout.addLayout(server_row)
        self.layout.addWidget(self.status_label)
        self.layout.addWidget(self.simulation_status_label)
        self.layout.addWidget(metrics)
        self.layout.addWidget(controls)
        self.layout.addWidget(speed_group)
        self.layout.addWidget(routes_group)
        self.layout.addWidget(self.layers_label)
        self.layout.addWidget(self.entity_counts_label)
        self.layout.addStretch()
        self.setWidget(self.container)

    def _display_speed_preview(self, slider_value):
        speed = slider_value / 10.0
        self.speed_value_label.setText(
            "Aucune limite" if speed == 0 else f"{speed:.1f} nœuds"
        )

    def _emit_speed(self):
        self.speedChanged.emit(self.speed_slider.value() / 10.0)

    def _select_route(self, route, checked):
        if not checked:
            self.route_buttons[route].setChecked(True)
        for key, button in self.route_buttons.items():
            button.setChecked(key == route)
        self.routeSelected.emit(route)

    def updateLayerStatus(self, layers):
        statuses = []
        for name, layer in layers.items():
            ready = layer is not None and layer.isValid()
            statuses.append(f"{name} {'✓' if ready else '✗'}")
        self.layers_label.setText("Couches QGIS : " + " · ".join(statuses))

    def updateEntityCounts(self, counts):
        """Affiche les nombres de features fournis par le contrôleur."""
        labels = (
            ("routes", "Routes"),
            ("ships", "Navires"),
            ("cetaceans", "Cétacés"),
            ("collisions", "Collisions"),
        )
        values = [f"{label} : {int(counts.get(key, 0))}" for key, label in labels]
        self.entity_counts_label.setText("Entités : " + " · ".join(values))

    def updateSimulationStatus(self, status):
        self.status_label.setText(status)

    def updateSimulationState(self, state, message):
        self.simulation_status_label.setText(message)
        self.start_button.setEnabled(state == "ready")
        self.pause_button.setEnabled(state == "running")
        self.resume_button.setEnabled(state == "paused")
        self.restart_button.setEnabled(
            state in ("ready", "running", "paused", "stopped", "finished")
        )

    def setServerStarted(self, started):
        self.server_button.setEnabled(not started)
        self.server_button.setText(
            "Serveur démarré" if started else "Démarrer le serveur"
        )
        self.server_label.setText(
            "Serveur : processus actif" if started else "Serveur : arrêté"
        )
        if not started:
            self.setApiReady(False)

    def setApiReady(self, ready):
        self.api_ready = bool(ready)
        self.controls_group.setEnabled(ready)
        self.speed_group.setEnabled(ready)
        self.routes_group.setEnabled(ready)
        if not ready:
            for button in self.route_buttons.values():
                button.setEnabled(False)
            for button in (
                self.start_button,
                self.pause_button,
                self.resume_button,
                self.restart_button,
            ):
                button.setEnabled(False)
        else:
            for button in self.route_buttons.values():
                button.setEnabled(True)

    def updateTimes(self, real_seconds, simulated_label):
        self.real_time_label.setText(f"Temps d'exécution : {real_seconds:.0f} s")
        self.simulated_time_label.setText(f"Temps simulé : {simulated_label}")

    def updateStatistics(
        self,
        collisions,
        deaths,
        expected_collisions=None,
        expected_deaths=None,
    ):
        self.collisions_label.setText(f"Collisions : {int(collisions)}")
        self.deaths_label.setText(f"Mortalité : {int(deaths)}")
        if expected_collisions is None or expected_deaths is None:
            self.expected_label.setText("Valeurs attendues : —")
        else:
            self.expected_label.setText(
                "Valeurs attendues : "
                f"{float(expected_collisions):.2f} collisions · "
                f"{float(expected_deaths):.2f} décès"
            )

    def setSpeedLimit(self, speed_knots):
        value = max(0, min(300, round(float(speed_knots) * 10)))
        self.speed_slider.blockSignals(True)
        self.speed_slider.setValue(value)
        self.speed_slider.blockSignals(False)
        self.speed_slider.setEnabled(getattr(self, "api_ready", False))
        self._display_speed_preview(value)
        self.speed_state_label.setText("Valeur confirmée par le serveur")

    def setSpeedPending(self, speed_knots):
        self.speed_slider.setEnabled(False)
        self.speed_state_label.setText(
            f"Envoi de {speed_knots:.1f} nœuds…"
            if speed_knots > 0
            else "Envoi de la suppression de limite…"
        )

    def setSpeedError(self, message):
        self.speed_slider.setEnabled(
            self.api_ready if hasattr(self, "api_ready") else True
        )
        self.speed_state_label.setText(f"Erreur : {message}")

    def setRouteMessage(self, message):
        self.status_label.setText(message)
