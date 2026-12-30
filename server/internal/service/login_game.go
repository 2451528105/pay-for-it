package service

import (
	"fmt"
	"server/internal/model"
	"server/pkg/consts"

	"github.com/redis/go-redis/v9"
)

func LoginGame(uid string) (*model.User, *model.Room, error) {
	//从redis中获取用户信息
	user, err := getUserFromHot(uid)
	//如果redis中没有，则从数据库中获取
	if err == redis.Nil {
		user = &model.User{}
		if err = svc.db.Where("uid=?", uid).First(user).Error; err != nil {
			//如果也没有就返回错误
			return nil, nil, err
		}
	}
	if err != nil {
		return nil, nil, err
	}
	user.Online = true
	if err = saveUserToHot(user); err != nil {
		return nil, nil, err
	}
	if user.RoomID == 0 {
		return user, nil, nil
	}
	room, err := getRoomFromHot(user.RoomID)

	if err != nil {
		return nil, nil, err
	}
	if room == nil {
		fmt.Println("房间不存在")
		user.RoomID = 0
		if err = saveUserToHot(user); err != nil {
			return nil, nil, err
		}
		return user, nil, nil
	}
	seatInfo := room.GetSeatByUID(uid)
	if seatInfo == nil {
		fmt.Println("未找到玩家的座位id")
		user.RoomID = 0
		if err = saveUserToHot(user); err != nil {
			return nil, nil, err
		}
		return user, nil, nil
	}
	if !seatInfo.Online {
		seatInfo.Online = true
		err := saveRoomToHot(room)
		if err != nil {
			return nil, nil, err
		}
	}
	svc.Push(consts.ROOM_INFO, ConverToPbRoom(room), room.GetUids(uid)...)
	return user, room, nil
}
