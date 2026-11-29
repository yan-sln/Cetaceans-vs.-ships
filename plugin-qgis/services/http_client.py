import json

from qgis.PyQt.QtCore import QByteArray, QObject, QUrl, pyqtSignal
from qgis.PyQt.QtNetwork import (
    QNetworkAccessManager,
    QNetworkReply,
    QNetworkRequest,
)


class HttpClient(QObject):
    """Client REST asynchrone pour le serveur Go."""

    healthReceived = pyqtSignal(dict)
    commandSucceeded = pyqtSignal(str, dict)
    requestFailed = pyqtSignal(str, str)

    def __init__(self, base_url="http://127.0.0.1:8765", parent=None):
        super().__init__(parent)

        self.base_url = base_url.rstrip("/")
        self.network = QNetworkAccessManager(self)

    def get_health(self):
        """Vérifie la disponibilité de l'API."""
        self._send_request("GET", "/health")

    def start(self):
        self._send_request("POST", "/simulation/start")

    def pause(self):
        self._send_request("POST", "/simulation/pause")

    def resume(self):
        self._send_request("POST", "/simulation/resume")

    def restart(self):
        self._send_request("POST", "/simulation/restart")

    def set_parameter(self, name, value):
        """Envoie un paramètre au serveur Go."""
        path = f"/simulation/parameters/{name}"
        self._send_request("PUT", path, {"value": value})

    def _send_request(self, method, path, payload=None):
        """Construit et envoie une requête HTTP asynchrone."""

        url = QUrl(self.base_url + path)
        request = QNetworkRequest(url)

        request.setHeader(
            QNetworkRequest.KnownHeaders.ContentTypeHeader,
            "application/json",
        )

        if method == "GET":
            reply = self.network.get(request)

        elif method == "POST":
            body = QByteArray(json.dumps(payload or {}).encode("utf-8"))
            reply = self.network.post(request, body)

        elif method == "PUT":
            body = QByteArray(json.dumps(payload or {}).encode("utf-8"))
            reply = self.network.put(request, body)

        else:
            self.requestFailed.emit(
                path,
                f"Méthode HTTP non prise en charge : {method}",
            )
            return

        reply.finished.connect(
            lambda r=reply, p=path, m=method: self._handle_response(r, m, p)
        )

    def _handle_response(self, reply, method, path):
        """Traite la réponse du serveur Go."""

        raw_data = bytes(reply.readAll()).decode(
            "utf-8",
            errors="replace",
        )

        network_error = reply.error() != QNetworkReply.NetworkError.NoError

        status_code = reply.attribute(QNetworkRequest.Attribute.HttpStatusCodeAttribute)

        try:
            data = json.loads(raw_data) if raw_data else {}
        except json.JSONDecodeError:
            data = {}

        if network_error or (status_code is not None and int(status_code) >= 400):
            message = data.get(
                "message",
                reply.errorString(),
            )

            self.requestFailed.emit(path, str(message))
            reply.deleteLater()
            return

        if path == "/health":
            self.healthReceived.emit(data)

        elif data.get("success", True) is False:
            self.requestFailed.emit(
                path,
                data.get("message", "Commande refusée par le serveur"),
            )

        else:
            self.commandSucceeded.emit(path, data)

        reply.deleteLater()
