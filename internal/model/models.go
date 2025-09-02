package model

// User represents a chat user
type User struct {
    ID       string `bson:"_id,omitempty" json:"id"`
    Username string `bson:"username" json:"username"`
    Email    string `bson:"email" json:"email"`
    Password string `bson:"password,omitempty" json:"-"`
}

// Chat represents a one-on-one chat
type Chat struct {
    ID           string   `bson:"_id,omitempty" json:"id"`
    Participants []string `bson:"participants" json:"participants"`
    CreatedAt    int64    `bson:"created_at" json:"created_at"`
}

// Message represents a chat message
type Message struct {
    ID        string `bson:"_id,omitempty" json:"id"`
    ChatID    string `bson:"chat_id" json:"chat_id"`
    SenderID  string `bson:"sender_id" json:"sender_id"`
    Content   string `bson:"content" json:"content"`
    Timestamp int64  `bson:"timestamp" json:"timestamp"`
}

// Group represents a chat group
type Group struct {
    ID        string   `bson:"_id,omitempty" json:"id"`
    Name      string   `bson:"name" json:"name"`
    Members   []string `bson:"members" json:"members"`
    CreatedAt int64    `bson:"created_at" json:"created_at"`
}

// GroupMessage represents a message in a group
type GroupMessage struct {
    ID        string `bson:"_id,omitempty" json:"id"`
    GroupID   string `bson:"group_id" json:"group_id"`
    SenderID  string `bson:"sender_id" json:"sender_id"`
    Content   string `bson:"content" json:"content"`
    Timestamp int64  `bson:"timestamp" json:"timestamp"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// RegisterRequest represents registration data
type RegisterRequest struct {
    Username string `json:"username"`
    Email    string `json:"email"`
    Password string `json:"password"`
}
