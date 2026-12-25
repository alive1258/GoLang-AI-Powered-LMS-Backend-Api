package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // tighten in prod
}

type Message struct {
	Channel string `json:"channel"` // room id, e.g. "course:<uuid>", "user:<uuid>"
	Type    string `json:"type"`    // chat|ai_stream|notification|presence
	Payload any    `json:"payload"`
}

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	rooms    map[string]bool
	userID   string
	mu       sync.Mutex
	hub      *Hub
}

type Hub struct {
	mu         sync.RWMutex
	clients    map[*Client]bool
	rooms      map[string]map[*Client]bool
	redis      *redis.Client
	instanceID string
}

func NewHub(rdb *redis.Client, instanceID string) *Hub {
	h := &Hub{
		clients:    map[*Client]bool{},
		rooms:      map[string]map[*Client]bool{},
		redis:      rdb,
		instanceID: instanceID,
	}
	go h.subscribeRedis()
	return h
}

// subscribeRedis listens for messages published by other instances.
func (h *Hub) subscribeRedis() {
	ctx := context.Background()
	sub := h.redis.PSubscribe(ctx, "ws:*")
	ch := sub.Channel()
	for msg := range ch {
		var m Message
		if err := json.Unmarshal([]byte(msg.Payload), &m); err != nil {
			continue
		}
		if msg.Channel == "ws:broadcast" {
			h.broadcastLocal(m)
		}
	}
}

func (h *Hub) broadcastLocal(m Message) {
	b, _ := json.Marshal(m)
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.rooms[m.Channel] {
		select {
		case c.send <- b:
		default:
			close(c.send)
			delete(h.rooms[m.Channel], c)
		}
	}
}

// Publish sends to a room across all instances.
func (h *Hub) Publish(ctx context.Context, m Message) error {
	b, _ := json.Marshal(m)
	return h.redis.Publish(ctx, "ws:broadcast", string(b)).Err()
}

func (h *Hub) Join(c *Client, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[room] == nil {
		h.rooms[room] = map[*Client]bool{}
	}
	h.rooms[room][c] = true
	c.mu.Lock()
	c.rooms[room] = true
	c.mu.Unlock()
}

func (h *Hub) Leave(c *Client, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.rooms[room], c)
	c.mu.Lock()
	delete(c.rooms, room)
	c.mu.Unlock()
}

func (h *Hub) HandleWS(c *gin.Context) {
	uid := c.GetString("user_id")
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}
	client := &Client{
		conn:   conn,
		send:   make(chan []byte, 64),
		rooms:  map[string]bool{},
		userID: uid,
		hub:    h,
	}
	h.mu.Lock()
	h.clients[client] = true
	h.mu.Unlock()

	// join personal room
	h.Join(client, "user:"+uid)

	go client.writePump()
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.mu.Lock()
		delete(c.hub.clients, c)
		c.hub.mu.Unlock()
		_ = c.conn.Close()
	}()
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		var in struct {
			Action  string `json:"action"` // join|leave|message
			Room    string `json:"room"`
			Type    string `json:"type"`
			Payload any    `json:"payload"`
		}
		if err := json.Unmarshal(data, &in); err != nil {
			continue
		}
		switch in.Action {
		case "join":
			c.hub.Join(c, in.Room)
		case "leave":
			c.hub.Leave(c, in.Room)
		case "message":
			_ = c.hub.Publish(context.Background(), Message{
				Channel: in.Room,
				Type:    in.Type,
				Payload: in.Payload,
			})
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			_ = c.conn.WriteMessage(websocket.TextMessage, msg)
		case <-ticker.C:
			_ = c.conn.WriteMessage(websocket.PingMessage, nil)
		}
	}
}