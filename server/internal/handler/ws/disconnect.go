package ws

import "server/internal/service"

func Disconnect(uid string) {
	service.Disconnect(uid)
}
