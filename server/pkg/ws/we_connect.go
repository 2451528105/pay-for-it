package ws

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

type Connection struct {
	Keys map[string]any
	conn *websocket.Conn
}

func (c *Connection) Close(code websocket.StatusCode, reason string) error {
	return c.conn.Close(code, reason)
}

func NewConnection(conn *websocket.Conn) *Connection {
	return &Connection{
		Keys: make(map[string]any),
		conn: conn,
	}
}
func (c *Connection) SendBinary(data []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.conn.Write(ctx, websocket.MessageBinary, data)
}
