package api

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"server/internal/simulation"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(_ *http.Request) bool {
		// Le serveur écoute uniquement sur localhost par défaut.
		return true
	},
}

type wsClient struct {
	connection *websocket.Conn
	send       chan simulation.Message
	done       chan struct{}
	once       sync.Once
}

func (c *wsClient) close() {
	c.once.Do(func() {
		close(c.done)
		_ = c.connection.Close()
	})
}

type Hub struct {
	runtime *simulation.Runtime
	mu      sync.Mutex
	clients map[*wsClient]struct{}
}

func NewHub(runtime *simulation.Runtime) *Hub {
	h := &Hub{
		runtime: runtime,
		clients: make(map[*wsClient]struct{}),
	}
	go h.broadcastLoop()
	return h
}

func (h *Hub) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	connection, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade: %v", err)
		return
	}

	client := &wsClient{
		connection: connection,
		send:       make(chan simulation.Message, 128),
		done:       make(chan struct{}),
	}

	// Enregistrement et snapshot sous le même verrou que la diffusion :
	// le snapshot est placé avant les deltas suivants dans la file du client.
	h.mu.Lock()
	h.clients[client] = struct{}{}
	client.send <- h.runtime.Snapshot()
	h.mu.Unlock()

	go h.writePump(client)
	h.readPump(client)
}

func (h *Hub) broadcastLoop() {
	for message := range h.runtime.Updates() {
		h.mu.Lock()
		for client := range h.clients {
			select {
			case client.send <- message:
			default:
				// Un client trop lent est déconnecté. Il recevra un snapshot
				// complet lors de sa prochaine connexion.
				delete(h.clients, client)
				client.close()
			}
		}
		h.mu.Unlock()
	}
}

func (h *Hub) readPump(client *wsClient) {
	defer h.remove(client)
	client.connection.SetReadLimit(1024 * 1024)
	_ = client.connection.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.connection.SetPongHandler(func(string) error {
		return client.connection.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	for {
		if _, _, err := client.connection.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Hub) writePump(client *wsClient) {
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	defer h.remove(client)

	for {
		select {
		case <-client.done:
			return
		case message := <-client.send:
			client.connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.connection.WriteJSON(message); err != nil {
				return
			}
		case <-ticker.C:
			client.connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.connection.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Hub) remove(client *wsClient) {
	h.mu.Lock()
	delete(h.clients, client)
	h.mu.Unlock()
	client.close()
}
