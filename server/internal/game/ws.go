package game

import (
	"github.com/coder/websocket"
)

const (
	heartbeat_period = 30
)

type connection struct {
	conn              *websocket.Conn
	disconnectHandler func()
}
