package websocket

import (
	"log"

	socketio "github.com/googollee/go-socket.io"
)

// Manager mengelola server WebSocket dan event-eventnya.
type Manager struct {
	server *socketio.Server
}

// NewManager membuat instance baru untuk WebSocket Manager.
func NewManager() *Manager {
	server := socketio.NewServer(nil)

	// Daftarkan event-event dasar
	server.OnConnect("/", func(s socketio.Conn) error {
		log.Println("Koneksi baru:", s.ID())
		return nil
	})

	server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		log.Println("Koneksi terputus:", s.ID(), reason)
	})

	server.OnError("/", func(s socketio.Conn, e error) {
		log.Println("Terjadi error:", e)
	})

	return &Manager{
		server: server,
	}
}

// GetServer mengembalikan server socket.io untuk diintegrasikan ke router HTTP.
func (m *Manager) GetServer() *socketio.Server {
	return m.server
}

// RegisterChatHandlers mendaftarkan handler spesifik untuk fitur chat.
func (m *Manager) RegisterChatHandlers(h *ChatHandler) {
	// Event untuk bergabung ke ruangan chat (one-on-one atau grup)
	m.server.OnEvent("/", "join_room", h.JoinRoom)

	// Event untuk mengirim pesan di chat one-on-one
	m.server.OnEvent("/", "send_message", h.SendMessage)

	// Event untuk mengirim pesan di chat grup
	m.server.OnEvent("/", "send_group_message", h.SendGroupMessage)
}