import sys
from pathlib import Path

from qgis.PyQt.QtCore import QObject, QProcess, pyqtSignal


class ServerManager(QObject):
    """Lance et supervise le processus Go."""

    processStarted = pyqtSignal()
    processFinished = pyqtSignal(int, QProcess.ExitStatus)
    statusChanged = pyqtSignal(str)

    standardOutputReceived = pyqtSignal(str)
    standardErrorReceived = pyqtSignal(str)

    def __init__(self, parent=None):
        super().__init__(parent)

        self.process = QProcess(self)
        self.process.setProcessChannelMode(QProcess.ProcessChannelMode.SeparateChannels)

        # Le dossier server/ est intégré au plugin, au même niveau que controllers/.
        plugin_dir = Path(__file__).resolve().parents[1]
        self.server_dir = plugin_dir / "server"

        if sys.platform == "win32":
            self.executable = self.server_dir / "bin" / "windows" / "simulation.exe"
        elif sys.platform.startswith("linux"):
            self.executable = self.server_dir / "bin" / "linux" / "simulation"
        else:
            self.executable = None

        self.process.started.connect(self._on_started)
        self.process.finished.connect(self._on_finished)
        self.process.errorOccurred.connect(self._on_error)

        self.process.readyReadStandardOutput.connect(self._read_stdout)
        self.process.readyReadStandardError.connect(self._read_stderr)

    def start(self, days=30, traffic=1, cetaceans=1, refresh_ms=50, variants=False, seed=1):
        """Lance l'exécutable Go embarqué, sans dépendre de go run."""

        if self.process.state() != QProcess.ProcessState.NotRunning:
            self.statusChanged.emit("Le processus Go est déjà démarré")
            return False

        if self.executable is None:
            self.statusChanged.emit(
                f"Système d'exploitation non pris en charge : {sys.platform}"
            )
            return False

        if not self.server_dir.is_dir():
            self.statusChanged.emit(f"Dossier serveur introuvable : {self.server_dir}")
            return False

        if not self.executable.is_file():
            self.statusChanged.emit(
                f"Exécutable serveur introuvable : {self.executable}"
            )
            return False

        # Les archives ZIP/installations QGIS peuvent perdre le bit exécutable.
        # On le rétablit à la volée sous Linux avant le lancement.
        if sys.platform.startswith("linux"):
            try:
                self.executable.chmod(0o755)
            except OSError as error:
                self.statusChanged.emit(
                    f"Impossible d'ajouter les droits d'exécution\
                    à {self.executable} : {error}"
                )
                return False

        self.process.setWorkingDirectory(str(self.server_dir))
        self.process.setProgram(str(self.executable))
        self.process.setArguments(
            [
                "-days", str(days),
                "-seed", str(seed),
                "-trafic", str(traffic),
                "-cetaces", str(cetaceans),
                "-refresh-ms", str(refresh_ms),
                *(["-variantes"] if variants else []),
            ]
        )

        self.statusChanged.emit("Démarrage du serveur Go...")
        self.process.start()
        return True

    def stop(self):
        """Arrête le serveur, puis force l'arrêt si nécessaire. Retourne le succès."""

        if self.process.state() == QProcess.ProcessState.NotRunning:
            self.statusChanged.emit("Le processus Go n'est pas démarré")
            return True

        self.statusChanged.emit("Arrêt du processus Go...")
        self.process.terminate()

        if self.process.waitForFinished(3000):
            self.statusChanged.emit("Processus Go arrêté proprement")
            return True

        if self.process.state() != QProcess.ProcessState.NotRunning:
            self.statusChanged.emit("Arrêt forcé du processus Go")
            self.process.kill()

        if self.process.waitForFinished(2000):
            self.statusChanged.emit("Processus Go arrêté (arrêt forcé)")
            return True

        self.statusChanged.emit("Échec de l'arrêt du processus Go")
        return False

    def is_running(self):
        return self.process.state() == QProcess.ProcessState.Running

    def _on_started(self):
        self.statusChanged.emit("Processus Go démarré - API en attente")
        self.processStarted.emit()

    def _on_finished(self, exit_code, exit_status):
        # Récupère les dernières sorties avant de terminer.
        self._read_stdout()
        self._read_stderr()

        self.statusChanged.emit(f"Processus Go arrêté (code {exit_code})")
        self.processFinished.emit(exit_code, exit_status)

    def _on_error(self, error):
        self.statusChanged.emit(
            f"Erreur du processus Go : {self.process.errorString()}"
        )

    def _read_stdout(self):
        data = bytes(self.process.readAllStandardOutput())

        if data:
            message = data.decode("utf-8", errors="replace")
            self.standardOutputReceived.emit(message)

    def _read_stderr(self):
        data = bytes(self.process.readAllStandardError())

        if data:
            message = data.decode("utf-8", errors="replace")
            self.standardErrorReceived.emit(message)
