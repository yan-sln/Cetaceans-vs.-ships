from pathlib import Path

from qgis.PyQt.QtCore import QObject, QProcess, QTimer, pyqtSignal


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

        # Arborescence :
        # projet/
        # ├── plugin-qgis/
        # └── server/

        project_dir = Path(__file__).resolve().parents[2]
        self.server_dir = project_dir / "server"
        self.main_file = self.server_dir / "cmd" / "simulation" / "main.go"

        self.process.started.connect(self._on_started)
        self.process.finished.connect(self._on_finished)
        self.process.errorOccurred.connect(self._on_error)

        self.process.readyReadStandardOutput.connect(self._read_stdout)
        self.process.readyReadStandardError.connect(self._read_stderr)

    def start(self):
        """Lance go run depuis le dossier server/."""

        if self.process.state() != QProcess.ProcessState.NotRunning:
            self.statusChanged.emit("Le processus Go est déjà démarré")
            return False

        if not self.server_dir.is_dir():
            self.statusChanged.emit(f"Dossier serveur introuvable : {self.server_dir}")
            return False

        if not self.main_file.is_file():
            self.statusChanged.emit(f"Point d'entrée Go introuvable : {self.main_file}")
            return False

        self.process.setWorkingDirectory(str(self.server_dir))
        self.process.setProgram("go")
        self.process.setArguments(
            [
                "run",
                "./cmd/simulation",
            ]
        )

        self.statusChanged.emit("Démarrage du processus Go...")
        self.process.start()

        return True

    def stop(self):
        """Demande l'arrêt du processus Go."""

        if self.process.state() == QProcess.ProcessState.NotRunning:
            return

        self.statusChanged.emit("Arrêt du processus Go...")
        self.process.terminate()

        QTimer.singleShot(3000, self._kill_if_running)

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

    def _kill_if_running(self):
        if self.process.state() != QProcess.ProcessState.NotRunning:
            self.statusChanged.emit("Arrêt forcé du processus Go")
            self.process.kill()
