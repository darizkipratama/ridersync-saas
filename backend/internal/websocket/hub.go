package websocket

import (
"sync"

"github.com/gorilla/websocket"
)

// Message represents a WebSocket message
type Message struct {
Type    string      `json:"type"`
Payload interface{} `json:"payload"`
}

// Client represents a WebSocket client
type Client struct {
Hub     *Hub
Conn    *websocket.Conn
Send    chan []byte
ID      string
EventID string
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
mu           sync.RWMutex
clients      map[*Client]bool
eventClients map[string]map[*Client]bool
broadcast    chan []byte
register     chan *Client
unregister   chan *Client
}

// NewHub creates a new Hub instance
func NewHub() *Hub {
return &Hub{
clients:      make(map[*Client]bool),
eventClients: make(map[string]map[*Client]bool),
broadcast:    make(chan []byte),
register:     make(chan *Client),
unregister:   make(chan *Client),
}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
for {
select {
case client := <-h.register:
h.mu.Lock()
h.clients[client] = true
if client.EventID != "" {
if _, ok := h.eventClients[client.EventID]; !ok {
h.eventClients[client.EventID] = make(map[*Client]bool)
}
h.eventClients[client.EventID][client] = true
}
h.mu.Unlock()
case client := <-h.unregister:
h.mu.Lock()
if _, ok := h.clients[client]; ok {
delete(h.clients, client)
close(client.Send)
if client.EventID != "" {
if eventMap, ok := h.eventClients[client.EventID]; ok {
delete(eventMap, client)
}
}
}
h.mu.Unlock()
case message := <-h.broadcast:
h.mu.RLock()
for client := range h.clients {
select {
case client.Send <- message:
default:
close(client.Send)
delete(h.clients, client)
}
}
h.mu.RUnlock()
}
}
}

// Register registers a new client
func (h *Hub) Register(client *Client) {
h.register <- client
}

// Unregister unregisters a client
func (h *Hub) Unregister(client *Client) {
h.unregister <- client
}

// Broadcast sends a message to all clients
func (h *Hub) Broadcast(message []byte) {
h.broadcast <- message
}

// BroadcastToEvent sends a message to all clients in a specific event
func (h *Hub) BroadcastToEvent(eventID string, message []byte) {
h.mu.RLock()
defer h.mu.RUnlock()
if eventMap, ok := h.eventClients[eventID]; ok {
for client := range eventMap {
select {
case client.Send <- message:
default:
close(client.Send)
delete(h.clients, client)
}
}
}
}

// GetClients returns all connected clients
func (h *Hub) GetClients() map[*Client]bool {
h.mu.RLock()
defer h.mu.RUnlock()
return h.clients
}
