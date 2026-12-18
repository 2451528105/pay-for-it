package handler

import (
	"fmt"
	"server/internal/pb"
	"server/pkg/ws"
)

func CreateRoom(c *ws.Connection, request *pb.CreateRoomRequest) {
	uid, ok := c.Keys["uid"].(string)
	if !ok {
		return
	}
	fmt.Println("welcome to Mr.Hua's first game.Have a good time,player " + uid)
}
