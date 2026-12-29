package ws

import (
	"server/internal/game"
	"server/internal/pb"
	"server/internal/service"
	"server/pkg/consts"
)

func ExitRoom(ctx game.Context, request *pb.ExitRoomRequest) {
	uid := ctx.UID()
	roomInfo, err := service.ExitRoom(uid)
	if err != nil {
		ctx.ErrResp(consts.ServerErr, err.Error())
		return
	}
	pushRoomInfo(ctx, roomInfo, uid)
	ctx.OKResp(
		&pb.ExitRoomResponse{},
	)
}
