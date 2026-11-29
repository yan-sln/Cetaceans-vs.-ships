import json

from qgis.PyQt.QtCore import QObject, QTimer, QUrl, pyqtSignal
from qgis.PyQt.QtWebSockets import QWebSocket


class WebSocketClient(QObject):
    """
    Client WebSocket du plugin QGIS.

    Reçoit les messages du serveur Go et les transmet
    au SimulationController via des signaux Qt.
    """

    connected = pyqtSignal()
    disconnected = pyqtSignal()
    messageReceived = pyqtSignal(dict)
    errorOccurred = pyqtSignal(str)

    def __init__(self, parent=None):
        super().__init__(parent)

        self.url = "ws://127.0.0.1:8765/ws"

        self.socket = QWebSocket()
        self.socket.setParent(self)

        self.reconnect_timer = QTimer(self)
        self.reconnect_timer.setInterval(2000)

        self._auto_reconnect = False
        self._connecting = False

        self.socket.connected.connect(self._on_connected)
        self.socket.disconnected.connect(self._on_disconnected)
        self.socket.textMessageReceived.connect(self._on_message_received)
        self.socket.errorOccurred.connect(self._on_error)

        self.reconnect_timer.timeout.connect(self._reconnect)

    @property
    def is_connected(self):
        return self.socket.isValid() and not self._connecting

    @property
    def is_connecting(self):
        return self._connecting

    def connect_to_server(self):
        """
        Ouvre la connexion WebSocket.
        """
        self._auto_reconnect = True

        if self.socket.isValid() or self._connecting:
            return

        self._connecting = True
        self.socket.open(QUrl(self.url))

    def disconnect_from_server(self):
        """
        Ferme volontairement la connexion.
        """
        self._auto_reconnect = False
        self._connecting = False

        self.reconnect_timer.stop()

        if self.socket.isValid():
            self.socket.close()

    def _on_connected(self):
        self._connecting = False
        self.reconnect_timer.stop()

        self.connected.emit()

    def _on_disconnected(self):
        self._connecting = False

        self.disconnected.emit()

        if self._auto_reconnect:
            self.reconnect_timer.start()

    def _reconnect(self):
        """
        Tente de rétablir la connexion.
        """
        self.reconnect_timer.stop()

        if not self._auto_reconnect:
            return

        if self.socket.isValid() or self._connecting:
            return

        self._connecting = True
        self.socket.open(QUrl(self.url))

    def _on_message_received(self, raw_message):
        """
        Convertit le JSON reçu en dictionnaire Python.
        """
        try:
            message = json.loads(raw_message)

            if not isinstance(message, dict):
                raise ValueError("Le message WebSocket doit être un objet JSON")

            self.messageReceived.emit(message)

        except (json.JSONDecodeError, ValueError) as error:
            self.errorOccurred.emit(f"Message WebSocket invalide : {error}")

    def _on_error(self, _error):
        self.errorOccurred.emit(self.socket.errorString())
