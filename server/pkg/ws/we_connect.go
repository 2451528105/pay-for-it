package ws

import (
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
		conn: conn,
	}
}
