package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gofiber/websocket/v2"
)

type Client struct {
	Conn   *websocket.Conn
	UserID string
}

type Message struct {
	Type    string `json:"type"`
	ChatID  string `json:"chat_id,omitempty"`
	Content any    `json:"content,omitempty"`
}

var (
	clients    = make(map[*Client]bool)
	clientsMux sync.RWMutex
)

func HandleWebSocket(c *websocket.Conn) {
	userID := c.Locals("userID").(string)
	client := &Client{Conn: c, UserID: userID}

	// Register client
	clientsMux.Lock()
	clients[client] = true
	clientsMux.Unlock()

	defer func() {
		clientsMux.Lock()
		delete(clients, client)
		clientsMux.Unlock()
		c.Close()
	}()

	for {
		messageType, message, err := c.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		if messageType == websocket.TextMessage {
			var msg Message
			if err := json.Unmarshal(message, &msg); err != nil {
				log.Printf("error unmarshaling message: %v", err)
				continue
			}

			// Broadcast message to all relevant clients
			broadcastMessage(client, msg)
		}
	}
}

func broadcastMessage(sender *Client, msg Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("error marshaling message: %v", err)
		return
	}

	clientsMux.RLock()
	defer clientsMux.RUnlock()

	for client := range clients {
		// Add logic here to determine which clients should receive the message
		// based on the message type and chat/group ID
		if client != sender {
			if err := client.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				log.Printf("error writing message to client: %v", err)
			}
		}
	}
}
