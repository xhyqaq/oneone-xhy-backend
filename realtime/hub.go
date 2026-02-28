package realtime

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type RoomEvent struct {
	Type   string `json:"type"`
	RoomID string `json:"roomId"`
	Reason string `json:"reason"`
	At     int64  `json:"at"`
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*websocket.Conn]struct{}
}

var defaultHub = &Hub{
	clients: map[string]map[*websocket.Conn]struct{}{},
}

func GetHub() *Hub {
	return defaultHub
}

func (h *Hub) Register(roomID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[roomID]; !ok {
		h.clients[roomID] = map[*websocket.Conn]struct{}{}
	}
	h.clients[roomID][conn] = struct{}{}
}

func (h *Hub) Unregister(roomID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	roomClients, ok := h.clients[roomID]
	if !ok {
		return
	}
	delete(roomClients, conn)
	if len(roomClients) == 0 {
		delete(h.clients, roomID)
	}
}

func (h *Hub) BroadcastRoomUpdate(roomID string, reason string) {
	h.mu.RLock()
	roomClients := h.clients[roomID]
	connections := make([]*websocket.Conn, 0, len(roomClients))
	for conn := range roomClients {
		connections = append(connections, conn)
	}
	h.mu.RUnlock()

	event := RoomEvent{
		Type:   "room_update",
		RoomID: roomID,
		Reason: reason,
		At:     time.Now().UnixMilli(),
	}

	for _, conn := range connections {
		_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if err := conn.WriteJSON(event); err != nil {
			_ = conn.Close()
			h.Unregister(roomID, conn)
		}
	}
}
