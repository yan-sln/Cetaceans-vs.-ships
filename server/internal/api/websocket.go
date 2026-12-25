package api

import (
	"log"
	"net/http"
	"sync"
	"time"

	"server/internal/simulation"

	"github.com/gorilla/websocket"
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
	connection      *websocket.Conn
	notify          chan struct{}
	done            chan struct{}
	once            sync.Once
	mu              sync.Mutex
	reliable        []simulation.Message
	pendingEntities map[string]simulation.EntityDTO
	pendingTime     float64
	latestStatus    *simulation.Message
	preferStatus    bool
}

func newWSClient(connection *websocket.Conn) *wsClient {
	return &wsClient{
		connection:      connection,
		notify:          make(chan struct{}, 1),
		done:            make(chan struct{}),
		pendingEntities: make(map[string]simulation.EntityDTO),
	}
}

func (c *wsClient) close() {
	c.once.Do(func() {
		close(c.done)
		if c.connection != nil {
			_ = c.connection.Close()
		}
	})
}

func (c *wsClient) enqueue(message simulation.Message) {
	c.mu.Lock()
	switch message.Type {
	case "snapshot":
		clear(c.pendingEntities)
		c.reliable = append(c.reliable[:0], message)
	case "entity_updates":
		if c.pendingEntities == nil {
			c.pendingEntities = make(map[string]simulation.EntityDTO)
		}
		for _, entity := range message.Entities {
			c.pendingEntities[entity.ID] = entity
		}
		c.pendingTime = message.SimulationTime
	case "simulation_status":
		msg := message
		c.latestStatus = &msg
	default:
		c.reliable = append(c.reliable, message)
	}
	c.mu.Unlock()

	select {
	case c.notify <- struct{}{}:
	default:
	}
}

func (c *wsClient) popNext() (simulation.Message, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.reliable) > 0 {
		msg := c.reliable[0]
		c.reliable[0] = simulation.Message{}
		c.reliable = c.reliable[1:]
		if len(c.reliable) == 0 {
			c.reliable = nil
		}
		return msg, true
	}

	if len(c.pendingEntities) > 0 && (c.latestStatus == nil || !c.preferStatus) {
		entities := make([]simulation.EntityDTO, 0, len(c.pendingEntities))
		for _, entity := range c.pendingEntities {
			entities = append(entities, entity)
		}
		clear(c.pendingEntities)
		c.preferStatus = true
		return simulation.Message{
			Type:           "entity_updates",
			SimulationTime: c.pendingTime,
			Entities:       entities,
		}, true
	}

	if c.latestStatus != nil {
		msg := *c.latestStatus
		c.latestStatus = nil
		c.preferStatus = false
		return msg, true
	}

	return simulation.Message{}, false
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

	client := newWSClient(connection)

	// Enregistrement et snapshot sous le même verrou que la diffusion :
	// le snapshot est placé avant les deltas suivants dans la file du client.
	h.mu.Lock()
	h.clients[client] = struct{}{}
	client.enqueue(h.runtime.Snapshot())
	h.mu.Unlock()

	go h.writePump(client)
	h.readPump(client)
}

func (h *Hub) broadcastLoop() {
	for message := range h.runtime.Updates() {
		h.mu.Lock()
		for client := range h.clients {
			client.enqueue(message)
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
		for {
			select {
			case <-client.done:
				return
			case <-ticker.C:
				_ = client.connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := client.connection.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			default:
			}
			message, ok := client.popNext()
			if !ok {
				break
			}
			_ = client.connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.connection.WriteJSON(message); err != nil {
				return
			}
		}

		select {
		case <-client.done:
			return
		case <-client.notify:
		case <-ticker.C:
			_ = client.connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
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
