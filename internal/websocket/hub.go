package websocket

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

// SeatUpdate برای پخش بروزرسانی
type SeatUpdate struct {
	MovieID string      `json:"movie_id"`
	Seats   interface{} `json:"seats"`
}

// Client اتصال WebSocket
type Client struct {
	Hub     *Hub
	Conn    *websocket.Conn
	Send    chan []byte
	MovieID string
}

// Hub مدیریت اتاق‌ها
type Hub struct {
	Rooms      map[string]map[*Client]bool // movieID -> clients
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan *SeatUpdate
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Rooms:      make(map[string]map[*Client]bool),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan *SeatUpdate),
	}
}

// Run باید در یک گوروتین اجرا شود
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			if _, ok := h.Rooms[client.MovieID]; !ok {
				h.Rooms[client.MovieID] = make(map[*Client]bool)
			}
			h.Rooms[client.MovieID][client] = true
			h.mu.Unlock()

		case client := <-h.Unregister:
			h.mu.Lock()
			if clients, ok := h.Rooms[client.MovieID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.Send)
					if len(clients) == 0 {
						delete(h.Rooms, client.MovieID)
					}
				}
			}
			h.mu.Unlock()

		case update := <-h.Broadcast:
			h.mu.RLock()
			clients, ok := h.Rooms[update.MovieID]
			h.mu.RUnlock()
			if !ok {
				continue
			}
			message, _ := json.Marshal(update)
			for client := range clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					h.Unregister <- client
				}
			}
		}
	}
}

// BroadcastSeats متدی برای ارسال آسان بروزرسانی
func (h *Hub) BroadcastSeats(movieID string, seats interface{}) {
	h.Broadcast <- &SeatUpdate{
		MovieID: movieID,
		Seats:   seats,
	}
}

// WritePump و ReadPump متدهای Client
func (c *Client) WritePump() {
	defer c.Conn.Close()
	for message := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			break
		}
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()
	for {
		if _, _, err := c.Conn.ReadMessage(); err != nil {
			break
		}
	}
}
