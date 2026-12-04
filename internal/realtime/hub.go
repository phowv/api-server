package realtime

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Hub struct {
	mu       sync.Mutex
	clients  map[*websocket.Conn]chan []byte
	upgrader websocket.Upgrader
}

func NewHub(allowedOrigin string) *Hub {
	return &Hub{
		clients: make(map[*websocket.Conn]chan []byte),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return r.Header.Get("Origin") == allowedOrigin
			},
		},
	}
}

func (h *Hub) remove(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if messages, ok := h.clients[conn]; ok {
		delete(h.clients, conn)
		close(messages)
	}
}

func (h *Hub) Broadcast(event *Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for conn, messages := range h.clients {
		select {
		case messages <- data:
		default:
			delete(h.clients, conn)
			close(messages)
		}
	}

	return nil
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	messages := make(chan []byte, 64)

	h.mu.Lock()
	h.clients[conn] = messages
	h.mu.Unlock()

	defer conn.Close()
	defer h.remove(conn)

	go func() {
		defer conn.Close()

		for message := range messages {
			conn.SetWriteDeadline(
				time.Now().Add(5 * time.Second),
			)

			if err := conn.WriteMessage(
				websocket.TextMessage,
				message,
			); err != nil {
				return
			}
		}
	}()

	conn.SetReadLimit(4096)

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}
