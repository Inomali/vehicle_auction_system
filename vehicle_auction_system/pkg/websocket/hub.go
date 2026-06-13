package websocket

import (
	"encoding/json"
	"sync"

	"vehicle_auction_system/pkg/logger"
)

type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type Hub struct {
	// Auction ID -> set of clients
	rooms      map[string]map[*Client]bool
	register   chan *Subscription
	unregister chan *Subscription
	broadcast  chan *BroadcastMessage
	mu         sync.RWMutex
}

type Subscription struct {
	Client *Client
	Room   string
}

type BroadcastMessage struct {
	Room    string
	Message *Message
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		register:   make(chan *Subscription, 256),
		unregister: make(chan *Subscription, 256),
		broadcast:  make(chan *BroadcastMessage, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case sub := <-h.register:
			h.mu.Lock()
			if _, ok := h.rooms[sub.Room]; !ok {
				h.rooms[sub.Room] = make(map[*Client]bool)
			}
			h.rooms[sub.Room][sub.Client] = true
			h.mu.Unlock()
			logger.Log.Infof("Client joined room: %s", sub.Room)

		case sub := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.rooms[sub.Room]; ok {
				if _, exists := clients[sub.Client]; exists {
					delete(clients, sub.Client)
					close(sub.Client.Send)
					if len(clients) == 0 {
						delete(h.rooms, sub.Room)
					}
				}
			}
			h.mu.Unlock()
			logger.Log.Infof("Client left room: %s", sub.Room)

		case msg := <-h.broadcast:
			h.mu.RLock()
			if clients, ok := h.rooms[msg.Room]; ok {
				data, err := json.Marshal(msg.Message)
				if err != nil {
					h.mu.RUnlock()
					continue
				}
				for client := range clients {
					select {
					case client.Send <- data:
					default:
						close(client.Send)
						delete(clients, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) Register(sub *Subscription) {
	h.register <- sub
}

func (h *Hub) Unregister(sub *Subscription) {
	h.unregister <- sub
}

func (h *Hub) BroadcastToRoom(room string, msg *Message) {
	h.broadcast <- &BroadcastMessage{
		Room:    room,
		Message: msg,
	}
}

func (h *Hub) GetRoomClientCount(room string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if clients, ok := h.rooms[room]; ok {
		return len(clients)
	}
	return 0
}
