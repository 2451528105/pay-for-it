package service

import (
	"fmt"
	"server/pkg/consts"
	"time"
)

func Disconnect(uid string) {
	user, err := getUserFromHot(uid)
	if err != nil {
		fmt.Println("getUserFromHot error:", err)
		return
	}
	user.Online = false
	user.LastOnlineTime = time.Now().Unix()
	if err = saveUserToHot(user); err != nil {
		fmt.Println("saveUserToHot error:", err)
		return
	}
	if user.RoomID == 0 {
		return
	}
	room, err := getRoomFromHot(user.RoomID)
	if err != nil {
		fmt.Println("getRoomFromHot error:", err)
		return
	}
	if room == nil {
		user.RoomID = 0
		if err = saveUserToHot(user); err != nil {
			fmt.Println("saveUserToHot error:", err)
		}
		return
	}
	seatInfo := room.GetSeatByUID(uid)
	if seatInfo == nil {
		fmt.Println("getSeatByUID error:", err)
		user.RoomID = 0
		if err = saveUserToHot(user); err != nil {
			fmt.Println("saveUserToHot error:", err)
		}
		return
	}
	seatInfo.Online = false
	if err = saveRoomToHot(room); err != nil {
		fmt.Println("saveRoomToHot error:", err)
		return
	}
	svc.Push(consts.ROOM_INFO, ConverToPbRoom(room), room.GetUids(uid)...)
}
