package ws

import (
	"fmt"
	"server/internal/game"
	"server/internal/pb"
)

func CreateRoom(ctx game.Context, request *pb.CreateRoomRequest) {
	fmt.Println("welcome to Mr.Hua's first game.Have a good time,player " + ctx.UID())
}
