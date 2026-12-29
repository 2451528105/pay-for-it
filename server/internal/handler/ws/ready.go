package ws

import (
	"fmt"
	"server/internal/game"
	"server/internal/pb"
	"server/internal/service"
	"server/pkg/consts"
)

func ReadyGame(ctx game.Context, request *pb.ReadyRequest) {
	uid := ctx.UID()
	fmt.Println("welcome to Mr.Hua's first game.Have a good time,player " + uid)
	room, err := service.ReadyGame(request.RoomId, request.SeatId, uid, request.Ready)
	if err != nil {
		ctx.ErrResp(consts.ServerErr, err.Error())
		return
	}
	pushRoomInfo(ctx, room, "")
	ctx.OKResp()
}
