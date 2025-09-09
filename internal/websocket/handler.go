package websocket

import (
	"backend-server/internal/model" // Pastikan nama package proyek Anda benar
	"log"

	socketio "github.com/googollee/go-socket.io"
)

// ChatHandler berisi semua fungsi yang menangani event chat.
type ChatHandler struct {
	server *socketio.Server
}

// NewChatHandler membuat instance baru untuk ChatHandler.
func NewChatHandler(server *socketio.Server) *ChatHandler {
	return &ChatHandler{
		server: server,
	}
}

// JoinRoom menangani event 'join_room' untuk chat one-on-one atau grup.
// Parameter roomID bisa berupa ChatID atau GroupID.
func (h *ChatHandler) JoinRoom(s socketio.Conn, roomID string) {
	s.Join(roomID)
	log.Printf("User %s bergabung ke ruangan: %s\n", s.ID(), roomID)

	// Memberi tahu semua user di ruangan, kecuali pengirim, bahwa ada user baru yang bergabung
	h.server.BroadcastToRoom("/", roomID, "user_joined", s.ID())
}

// SendMessage menangani event 'send_message' untuk chat one-on-one.
// Payload yang diterima adalah struct model.Message.
func (h *ChatHandler) SendMessage(s socketio.Conn, payload model.Message) {
	// Di sini Anda bisa menyimpan payload.Message ke database
	// Contoh:
	// repository.SaveMessage(&payload)

	log.Printf("Pesan diterima di chat '%s' dari user '%s': %s\n", payload.ChatID, payload.SenderID, payload.Content)

	// Mengirim pesan ke semua orang di ruangan chat one-on-one
	h.server.BroadcastToRoom("/", payload.ChatID, "receive_message", payload)
}

// SendGroupMessage menangani event 'send_group_message' untuk chat grup.
// Payload yang diterima adalah struct model.GroupMessage.
func (h *ChatHandler) SendGroupMessage(s socketio.Conn, payload model.GroupMessage) {
	// Di sini Anda bisa menyimpan payload.GroupMessage ke database
	// Contoh:
	// repository.SaveGroupMessage(&payload)

	log.Printf("Pesan diterima di grup '%s' dari user '%s': %s\n", payload.GroupID, payload.SenderID, payload.Content)

	// Mengirim pesan ke semua anggota di grup
	h.server.BroadcastToRoom("/", payload.GroupID, "receive_group_message", payload)
}