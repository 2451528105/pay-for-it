package ws

import (
	"server/internal/game"
	"server/internal/model"
	"server/internal/service"
	"server/pkg/consts"
)

func pushRoomInfo(ctx game.Context, roomInfo *model.Room, exceptUid string) {
	var uids []string
	for i := range roomInfo.Seats {
		if roomInfo.Seats[i].UID != "" && roomInfo.Seats[i].UID != exceptUid {
			uids = append(uids, roomInfo.Seats[i].UID)
		}
	}
	ctx.Push(consts.RoomInfo, service.ConverToPbRoom(roomInfo), uids...)
}
