package websocket

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// The default Origin check only allows browser connections from the same host.
var upgrader = websocket.Upgrader{}

type Hub struct {
	clients map[*client]struct{}
	mu      sync.RWMutex
}

type client struct {
	conn    *websocket.Conn
	userID  int
	chatID  int
	allowed func() bool
	writeMu sync.Mutex
}

func NewHub() *Hub {
	return &Hub{clients: make(map[*client]struct{})}
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request, userID, chatID int, allowed func() bool, onMessage func([]byte)) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(64 << 10)
	c := &client{conn: conn, userID: userID, chatID: chatID, allowed: allowed}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
		conn.Close()
	}()
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		// Membership may have changed since the connection was opened.
		if !allowed() {
			return
		}
		onMessage(data)
	}
}

func (h *Hub) connections() []*client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	return clients
}

func send(c *client, data interface{}) error {
	if !c.allowed() {
		c.conn.Close()
		return nil
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.conn.WriteJSON(data)
}

func (h *Hub) SendToChat(chatID int, data interface{}, excludeUserID int) {
	for _, c := range h.connections() {
		if c.chatID == chatID && c.userID != excludeUserID {
			if err := send(c, data); err != nil {
				log.Printf("WebSocket send failed: %v", err)
				c.conn.Close()
			}
		}
	}
}

func (h *Hub) CloseUser(userID int) {
	for _, c := range h.connections() {
		if c.userID == userID {
			c.conn.Close()
		}
	}
}

func (h *Hub) CloseChat(chatID int) {
	for _, c := range h.connections() {
		if c.chatID == chatID {
			c.conn.Close()
		}
	}
}
