package ws

import (
	"server/internal/game"
	"server/internal/pb"
	"server/internal/service"
	"server/pkg/consts"
)

func JoinRoom(ctx game.Context, request *pb.JoinRoomRequest) {
	uid := ctx.UID()
	roomInfo, err := service.JoinRoom(request.RoomId, uid)
	if err != nil {
		ctx.ErrResp(consts.ServerErr, err.Error())
		return
	}
	pushRoomInfo(ctx, roomInfo, uid)
	ctx.OKResp(
		&pb.JoinRoomResponse{
			RoomInfo: service.ConverToPbRoom(roomInfo),
		},
	)
}
