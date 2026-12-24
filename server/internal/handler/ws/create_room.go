package ws

import (
	"fmt"
	"server/internal/game"
	"server/internal/pb"
	"server/internal/service"
	"server/pkg/consts"
)

func CreateRoom(ctx game.Context, request *pb.CreateRoomRequest) {
	fmt.Println("welcome to Mr.Hua's first game.Have a good time,player " + ctx.UID())
	uid := ctx.UID()
	room, err := service.CreateRoom(uid, consts.RoomType(request.RoomType),
		consts.GameMode(request.GameMode), request.RoomName)
	if err != nil {
		ctx.ErrResp(consts.ServerErr, err.Error())
		return
	}
	ctx.OKResp(
		&pb.CreateRoomResponse{
			RoomInfo: service.ConverToPbRoom(room),
		},
	)
}
