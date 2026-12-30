package service

import (
	"fmt"
	"server/internal/config"
	"server/internal/pb"
	"server/pkg/consts"
	"strings"
	"time"
)

func CheckOffline() (rooms []*pb.RoomInfo) {
	kickTimeout := config.Cfg.Offline.KickTimeout
	if kickTimeout <= 0 {
		kickTimeout = 30 * time.Second
	}
	hotTimeout := config.Cfg.Offline.HotTimeout
	if hotTimeout <= 0 {
		hotTimeout = 900 * time.Second
	}
	rooms = make([]*pb.RoomInfo, 0)
	tick := uint64(0)
	for {
		keys, next, err := svc.rds.Scan(svc.ctx, tick, "users:*", 50).Result()
		if err != nil {
			return rooms
		}
		for _, key := range keys {
			fmt.Println(key)
			handleOffline(strings.TrimPrefix(key, "users:"))
		}
		tick = next
		if tick == 0 {
			break
		}
	}
	return
}

func handleOffline(uid string) {
	user, err := getUserFromHot(uid)
	if err != nil {
		fmt.Println("getUserFromHot error: ", err)
		return
	}
	if user == nil || user.Online {
		return
	}
	//判断玩家是否在房间
	if user.RoomID != 0 {
		room, err := getRoomFromHot(user.RoomID)
		if err != nil {
			fmt.Println(err)
			return
		}
		if room == nil {
			fmt.Println("user<", uid, "> room<", user.RoomID, "> not found.code err")
			user.RoomID = 0
			if err = saveUserToHot(user); err != nil {
				fmt.Println("saveUserToHot error: ", err)
			}
			return
		}
		if room.Status == consts.RoomStatus_Playing {
			return
		}
		if time.Now().Unix()-user.LastOnlineTime >= int64(config.Cfg.Offline.KickTimeout.Seconds()) {
			ExitRoom(uid)
			return
		}
		return
	}
	if time.Now().Unix()-user.LastOnlineTime >= int64(config.Cfg.Offline.HotTimeout.Seconds()) {
		deleteUserFromHot(uid)
	}
}
