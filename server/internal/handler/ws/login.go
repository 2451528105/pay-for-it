package ws

import (
	"fmt"
	"server/internal/game"
	"server/internal/pb"
	"server/internal/service"
	"server/pkg/consts"
)

func LoginGame(ctx game.Context, request *pb.LoginGameRequest) {
	uid := ctx.UID()
	fmt.Println("welcome to Mr.Hua's first game.Have a good time,player " + uid)
	user, room, err := service.LoginGame(uid)
	if err != nil {
		ctx.ErrResp(consts.ServerErr, err.Error())
		return
	}
	ctx.OKResp(&pb.LoginGameResponse{
		UserInfo: service.ConverToPbUser(user),
		RoomInfo: service.ConverToPbRoom(room),
	})
}
