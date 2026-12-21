package ws

import (
	"fmt"
	"server/internal/game"
	"server/internal/pb"
)

func LoginGame(ctx game.Context, request *pb.LoginGameRequest) {
	uid := ctx.UID()
	fmt.Println("welcome to Mr.Hua's first game.Have a good time,player " + uid)
	ctx.OKResp()
}
