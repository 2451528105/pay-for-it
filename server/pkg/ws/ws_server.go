package ws

type WebsocketServer struct {
	onByteMessage func(c *Connection, msg []byte)
	onTextMessage func(msg string)
	onDisconnect  func(uid string)
}

func NewWebsocketServer() *WebsocketServer {
	return &WebsocketServer{}
}

func (s *WebsocketServer) HandleByteMessage(fn func(c *Connection, msg []byte)) {
	s.onByteMessage = fn
}

func (s *WebsocketServer) HandleTextMessage(fn func(msg string)) {
	s.onTextMessage = fn
}
func (s *WebsocketServer) HandleDisconnect(fn func(uid string)) {
	s.onDisconnect = fn
}

func (s *WebsocketServer) OnByteMessage(c *Connection, msg []byte) {
	s.onByteMessage(c, msg)
}

func (s *WebsocketServer) OnTextMessage(msg string) {
	s.onTextMessage(msg)
}

func (s *WebsocketServer) OnDisconnect(uid string) {
	s.onDisconnect(uid)
}
