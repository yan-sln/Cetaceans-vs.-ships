from secrets import randbelow

from qgis.PyQt.QtCore import Qt, pyqtSignal
from qgis.PyQt.QtWidgets import (
    QCheckBox,
    QComboBox,
    QDockWidget,
    QGroupBox,
    QHBoxLayout,
    QLabel,
    QPushButton,
    QSlider,
    QSpinBox,
    QVBoxLayout,
    QWidget,
)


class SimulationDock(QDockWidget):
    """Panneau compact de pilotage de la simulation."""

    serverToggleRequested = pyqtSignal()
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

    SHIP_SPEED_MIN_KN = 5
    SHIP_SPEED_UNLIMITED_POS = 30

    def __init__(self, parent=None):
        super().__init__("Cetaceans vs Ships", parent)
        self.setObjectName("CetaceansVsShipsDock")

        self._confirmed_speed_knots = None
        self._pending_speed_knots = None
        self._speed_error_message = None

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
        self.server_button.clicked.connect(self.serverToggleRequested.emit)
        server_row.addWidget(self.server_label, 1)
        self.duration_combo = QComboBox()
        for days in (30, 60, 90, 180, 365):
            self.duration_combo.addItem(f"{days} jours", days)
        self.duration_combo.setToolTip(
            "Durée fixée au démarrage du serveur. Réinitialiser conserve ce choix."
        )
        self.traffic_combo = self._multiplier_combo()
        self.traffic_combo.setToolTip(
            "×1 correspond au trafic de référence. "
            "Le nombre de bateaux d’observation reste fixe."
        )
        self.cetacean_combo = self._multiplier_combo()
        self.cetacean_combo.setToolTip(
            "Le même facteur est appliqué à chaque espèce. ×1 garde la population de référence."
        )
        self.seed_input = QSpinBox()
        self.seed_input.setRange(1, 999_999_999)
        self.seed_input.setValue(1)
        self.seed_input.setToolTip(
            "Garde la même seed et les mêmes réglages pour rejouer un essai."
        )
        self.seed_button = QPushButton("Aléatoire")
        self.seed_button.setToolTip("Choisir une autre seed avant de lancer le serveur")
        self.seed_button.clicked.connect(self._draw_seed)
        server_row.addWidget(QLabel("Seed :"))
        server_row.addWidget(self.seed_input)
        server_row.addWidget(self.seed_button)
        server_row.addWidget(self.server_button)

        settings_row = QHBoxLayout()
        for label, combo in (
            ("Durée", self.duration_combo),
            ("Trafic", self.traffic_combo),
            ("Cétacés", self.cetacean_combo),
        ):
            settings_row.addWidget(QLabel(f"{label} :"))
            settings_row.addWidget(combo, 1)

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

        # Limite de vitesse des navires.
        # La butée droite (30) représente aucune limite globale (0 envoyé à l'API).
        speed_group = QGroupBox("Limite de vitesse des navires")
        speed_layout = QVBoxLayout(speed_group)

        speed_row = QHBoxLayout()

        self.speed_slider = QSlider(Qt.Orientation.Horizontal)
        self.speed_slider.setRange(
            self.SHIP_SPEED_MIN_KN,
            self.SHIP_SPEED_UNLIMITED_POS,
        )
        self.speed_slider.setSingleStep(1)
        self.speed_slider.setPageStep(5)
        self.speed_slider.setTickPosition(QSlider.TickPosition.TicksBelow)
        self.speed_slider.setTickInterval(5)
        self.speed_slider.setValue(self.SHIP_SPEED_UNLIMITED_POS)
        self.speed_slider.setTracking(False)
        self.speed_slider.sliderMoved.connect(self._preview_speed)
        self.speed_slider.valueChanged.connect(self._emit_speed)
        self.speed_slider.sliderReleased.connect(
            self._refresh_speed_label_after_release
        )

        speed_row.addWidget(QLabel(f"{self.SHIP_SPEED_MIN_KN} kn"))
        speed_row.addWidget(self.speed_slider, 1)
        speed_row.addWidget(QLabel("Illimitée"))

        self.speed_state_label = QLabel(self._format_confirmed_speed(None))

        speed_layout.addLayout(speed_row)
        speed_layout.addWidget(self.speed_state_label)

        self.speed_group = speed_group
        speed_group.setEnabled(False)

        # Sélection visuelle des routes alternatives.
        routes_group = QGroupBox("Routes secondaires des ferries")
        routes_layout = QHBoxLayout(routes_group)

        self.variants_box = QCheckBox("Activer les détours")
        self.variants_box.setToolTip(
            "Avant de démarrer, partager le trafic de trois lignes entre les deux trajets."
        )
        routes_layout.addWidget(self.variants_box)
        self.route_buttons = {}
        labels = {
            "A": "Santa Cruz de Tenerife – Agaete",
            "B": "San Sebastián de La Gomera – Los Cristianos",
            "C": "Las Palmas – Morro Jable",
        }

        for route in ("A", "B", "C"):
            button = QPushButton(f"Voir {route}")
            button.setToolTip(labels[route] + " · Recliquer pour tout afficher")
            button.setEnabled(False)
            button.setCheckable(True)
            button.clicked.connect(
                lambda checked, key=route: self._select_route(key, checked)
            )
            routes_layout.addWidget(button)
            self.route_buttons[route] = button

        self.routes_group = routes_group

        # État des couches QGIS
        self.layers_label = QLabel("Couches QGIS : non initialisées")
        self.layers_label.setWordWrap(True)

        self.entity_counts_label = QLabel("Entités : —")
        self.entity_counts_label.setWordWrap(True)

        # Assemblage du panneau
        header = QHBoxLayout()
        header.addWidget(self.title_label, 1)
        header.addWidget(QLabel("Actualisation :"))
        self.refresh_combo = QComboBox()
        self.refresh_combo.addItem("20 Hz (par défaut)", 50)
        self.refresh_combo.addItem("4 Hz", 250)
        self.refresh_combo.addItem("1 Hz", 1000)
        self.refresh_combo.setToolTip(
            "Fréquence cible de la carte. À 1 Hz, les positions arrivent environ "
            "une fois par seconde. Le moteur calcule toujours chaque pas."
        )
        header.addWidget(self.refresh_combo)
        self.layout.addLayout(header)
        self.layout.addLayout(server_row)
        self.layout.addLayout(settings_row)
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

    @classmethod
    def _slider_pos_to_speed(cls, pos):
        pos_int = int(pos)
        if pos_int >= cls.SHIP_SPEED_UNLIMITED_POS:
            return 0.0
        return float(pos_int)

    @classmethod
    def _speed_to_slider_pos(cls, speed_knots):
        if speed_knots is None or float(speed_knots) <= 0.0:
            return cls.SHIP_SPEED_UNLIMITED_POS
        pos = int(round(float(speed_knots)))
        return max(cls.SHIP_SPEED_MIN_KN, min(cls.SHIP_SPEED_UNLIMITED_POS, pos))

    @staticmethod
    def _format_speed_value(speed_knots):
        value = float(speed_knots)
        if value <= 0.0:
            return "aucune limite"
        if abs(value - round(value)) < 1e-6:
            return f"{int(round(value))} nœuds"
        return f"{value:.1f} nœuds"

    @classmethod
    def _format_confirmed_speed(cls, speed_knots):
        if speed_knots is None:
            return "Limite active : en attente du serveur"
        value = float(speed_knots)
        if value <= 0.0:
            return "Aucune limite active"
        return f"Limite active : {cls._format_speed_value(value)}"

    def _sync_slider_position(self, speed_knots):
        if self.speed_slider.isSliderDown():
            return
        pos = self._speed_to_slider_pos(speed_knots)
        self.speed_slider.blockSignals(True)
        try:
            self.speed_slider.setValue(pos)
        finally:
            self.speed_slider.blockSignals(False)

    def _preview_speed(self, position):
        target = self._slider_pos_to_speed(position)
        if target <= 0.0:
            self.speed_state_label.setText("Relâcher pour appliquer : aucune limite")
        else:
            self.speed_state_label.setText(
                f"Relâcher pour appliquer : {self._format_speed_value(target)}"
            )

    def _emit_speed(self, position):
        """Envoie la valeur sélectionnée au contrôleur."""
        self.speedChanged.emit(self._slider_pos_to_speed(position))

    def _refresh_speed_label_after_release(self):
        if self._pending_speed_knots is not None:
            self.speed_state_label.setText(
                f"Envoi : {self._format_speed_value(self._pending_speed_knots)}…"
            )
            return

        if self.speed_slider.sliderPosition() == self.speed_slider.value():
            self._sync_slider_position(self._confirmed_speed_knots)

        if self._speed_error_message is not None:
            self.speed_state_label.setText(
                "Échec de l'envoi. "
                f"{self._format_confirmed_speed(self._confirmed_speed_knots)}"
            )
            self.speed_state_label.setToolTip(self._speed_error_message)
        else:
            self.speed_state_label.setText(
                self._format_confirmed_speed(self._confirmed_speed_knots)
            )
            self.speed_state_label.setToolTip("")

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
            route = ""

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

    @staticmethod
    def _multiplier_combo():
        combo = QComboBox()
        for factor in (0.5, 1, 1.5, 2, 3):
            label = str(factor).replace(".", ",")
            combo.addItem(f"×{label}", factor)
        combo.setCurrentIndex(1)
        return combo

    def _draw_seed(self):
        # On saute la valeur actuelle pour avoir une nouvelle seed à chaque clic.
        value = 1 + randbelow(self.seed_input.maximum() - 1)
        if value >= self.seed_input.value():
            value += 1
        self.seed_input.setValue(value)

    def setServerStarted(self, started):
        self.seed_input.setEnabled(not started)
        self.seed_button.setEnabled(not started)
        self.variants_box.setEnabled(not started)
        for button in self.route_buttons.values():
            button.setChecked(False)
        self.refresh_combo.setEnabled(not started)
        self.duration_combo.setEnabled(not started)
        self.traffic_combo.setEnabled(not started)
        self.cetacean_combo.setEnabled(not started)
        self.server_button.setEnabled(True)

        self.server_button.setText(
            "Arrêter le serveur" if started else "Démarrer le serveur"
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
        show_variants = ready and self.variants_box.isChecked()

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
                button.setEnabled(show_variants)

    def updateTimes(self, real_seconds, simulated_label, simulated_seconds=0):
        label = f"Temps d'exécution : {real_seconds:.0f} s"
        if real_seconds >= 1:
            # Un pas représente une minute simulée.
            rate = simulated_seconds / (60 * real_seconds)
            label += f"  ·  Moyenne : {rate:.1f} pas/s"
        self.real_time_label.setText(label)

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
        """Met à jour la limite de vitesse confirmée par le serveur."""
        self._confirmed_speed_knots = (
            None if speed_knots is None else float(speed_knots)
        )
        self._pending_speed_knots = None
        self._speed_error_message = None

        if not self.speed_slider.isSliderDown():
            self._sync_slider_position(self._confirmed_speed_knots)
            self.speed_state_label.setText(
                self._format_confirmed_speed(self._confirmed_speed_knots)
            )
            self.speed_state_label.setToolTip("")

    def setSpeedPending(self, speed_knots):
        """Indique qu'une modification est en cours d'envoi."""
        value = float(speed_knots)
        self._pending_speed_knots = value
        self._speed_error_message = None
        self.speed_state_label.setText(f"Envoi : {self._format_speed_value(value)}…")
        self.speed_state_label.setToolTip("")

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
        """Affiche l'erreur et conserve la dernière limite confirmée."""
        self._pending_speed_knots = None
        self._speed_error_message = str(message)

        if not self.speed_slider.isSliderDown():
            self._sync_slider_position(self._confirmed_speed_knots)
            self.speed_state_label.setText(
                "Échec de l'envoi. "
                f"{self._format_confirmed_speed(self._confirmed_speed_knots)}"
            )
            self.speed_state_label.setToolTip(self._speed_error_message)

    def setRouteMessage(self, message):
        self.status_label.setText(message)
