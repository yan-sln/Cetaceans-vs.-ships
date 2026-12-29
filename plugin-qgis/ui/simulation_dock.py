from qgis.PyQt.QtCore import pyqtSignal
from qgis.PyQt.QtWidgets import (
    QDockWidget,
    QDoubleSpinBox,
    QGroupBox,
    QHBoxLayout,
    QLabel,
    QPushButton,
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
    simulationSpeedChanged = pyqtSignal(float)
    speedChanged = pyqtSignal(float)
    routeSelected = pyqtSignal(str)

    SIMULATION_SPEED_PRESETS = (
        ("x0.5", 5.0),
        ("x1", 10.0),
        ("x2", 20.0),
        ("x5", 50.0),
        ("x10", 100.0),
        ("x20", 200.0),
    )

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

        # Vitesse de simulation (cadence en pas/s, dt reste fixé à 60 s).
        sim_speed_group = QGroupBox("Vitesse de simulation")
        sim_speed_layout = QVBoxLayout(sim_speed_group)
        sim_speed_row = QHBoxLayout()

        self.sim_speed_buttons = {}
        for label, sps in self.SIMULATION_SPEED_PRESETS:
            button = QPushButton(label)
            button.setCheckable(True)
            button.setChecked(sps == 10.0)
            button.clicked.connect(
                lambda checked, value=sps: self._select_sim_speed(value, checked)
            )
            sim_speed_row.addWidget(button)
            self.sim_speed_buttons[sps] = button

        self.sim_speed_state_label = QLabel(self._format_sim_speed(10.0))
        sim_speed_layout.addLayout(sim_speed_row)
        sim_speed_layout.addWidget(self.sim_speed_state_label)

        self.sim_speed_group = sim_speed_group
        sim_speed_group.setEnabled(False)

        # Vitesse maximale des navires.
        # 0 signifie : aucune limite globale.
        speed_group = QGroupBox("Vitesse maximale des navires")
        speed_layout = QVBoxLayout(speed_group)

        speed_row = QHBoxLayout()

        self.speed_input = QDoubleSpinBox()
        self.speed_input.setRange(0.0, 30.0)
        self.speed_input.setDecimals(1)
        self.speed_input.setSingleStep(0.1)
        self.speed_input.setSuffix(" nœuds")
        self.speed_input.setSpecialValueText("Aucune limite")
        self.speed_input.setValue(0.0)
        self.speed_input.setMinimumWidth(120)

        self.speed_send_button = QPushButton("Envoyer")
        self.speed_send_button.clicked.connect(self._emit_speed)

        speed_row.addWidget(QLabel("Nouvelle valeur (max 50):"))
        speed_row.addWidget(self.speed_input, 1)
        speed_row.addWidget(self.speed_send_button)

        self.speed_state_label = QLabel("Valeur non encore confirmée")

        speed_layout.addLayout(speed_row)
        speed_layout.addWidget(self.speed_state_label)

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

        # État des couches QGIS
        self.layers_label = QLabel("Couches QGIS : non initialisées")
        self.layers_label.setWordWrap(True)

        self.entity_counts_label = QLabel("Entités : —")
        self.entity_counts_label.setWordWrap(True)

        # Assemblage du panneau
        self.layout.addWidget(self.title_label)
        self.layout.addLayout(server_row)
        self.layout.addWidget(self.status_label)
        self.layout.addWidget(self.simulation_status_label)
        self.layout.addWidget(metrics)
        self.layout.addWidget(controls)
        self.layout.addWidget(sim_speed_group)
        self.layout.addWidget(speed_group)
        self.layout.addWidget(routes_group)
        self.layout.addWidget(self.layers_label)
        self.layout.addWidget(self.entity_counts_label)
        self.layout.addStretch()

        self.setWidget(self.container)

    def _emit_speed(self):
        """Envoie la valeur saisie au contrôleur."""
        self.speedChanged.emit(float(self.speed_input.value()))

    @staticmethod
    def _format_sim_speed(steps_per_second):
        sps = float(steps_per_second)
        minutes = int(round(sps))
        if minutes >= 60:
            hours, rem = divmod(minutes, 60)
            sim_label = f"{hours} h {rem:02d}" if rem else f"{hours} h"
        else:
            sim_label = f"{minutes} min"
        return f"{sps:g} pas/s ({sim_label} simulées / s)"

    def _select_sim_speed(self, steps_per_second, checked):
        if not checked:
            self.sim_speed_buttons[steps_per_second].setChecked(True)
            return

        for value, button in self.sim_speed_buttons.items():
            button.setChecked(value == steps_per_second)

        self.simulationSpeedChanged.emit(float(steps_per_second))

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
            state
            in (
                "ready",
                "running",
                "paused",
                "stopped",
                "finished",
            )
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
        self.sim_speed_group.setEnabled(ready)
        self.speed_group.setEnabled(ready)
        self.routes_group.setEnabled(ready)

        if not ready:
            for button in self.sim_speed_buttons.values():
                button.setEnabled(False)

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
            for button in self.sim_speed_buttons.values():
                button.setEnabled(True)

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
        """
        Met à jour la valeur confirmée par le serveur.

        Important : ne modifie pas le champ de saisie.
        Les mises à jour WebSocket ne doivent pas écraser
        la valeur que l'utilisateur est en train de saisir.
        """
        self.speed_send_button.setEnabled(getattr(self, "api_ready", False))

        self.speed_state_label.setText("Valeur confirmée par le serveur")

    def setSpeedPending(self, speed_knots):
        """Indique qu'une modification est en cours d'envoi."""
        self.speed_send_button.setEnabled(False)

        if speed_knots > 0:
            message = f"Envoi de {speed_knots:.1f} nœuds…"
        else:
            message = "Envoi de la suppression de limite…"

        self.speed_state_label.setText(message)

    def setSimulationSpeed(self, steps_per_second):
        """Met à jour la cadence confirmée par le serveur."""
        sps = float(steps_per_second)
        for value, button in self.sim_speed_buttons.items():
            button.setChecked(abs(value - sps) < 1e-6)
        self.sim_speed_group.setEnabled(getattr(self, "api_ready", False))
        self.sim_speed_state_label.setText(self._format_sim_speed(sps))

    def setSimulationSpeedPending(self, steps_per_second):
        """Indique qu'un changement de cadence est en cours d'envoi."""
        self.sim_speed_group.setEnabled(False)
        self.sim_speed_state_label.setText(
            f"Envoi de {float(steps_per_second):g} pas/s…"
        )

    def setSimulationSpeedError(self, message):
        """Affiche l'erreur et réactive les boutons de cadence."""
        self.sim_speed_group.setEnabled(getattr(self, "api_ready", False))
        self.sim_speed_state_label.setText(f"Erreur : {message}")

    def setSpeedError(self, message):
        """Affiche l'erreur et autorise une nouvelle tentative."""
        self.speed_send_button.setEnabled(getattr(self, "api_ready", False))

        self.speed_state_label.setText(f"Erreur : {message}")

    def setRouteMessage(self, message):
        self.status_label.setText(message)
