package service

import (
	"encoding/json"
	"fmt"
	"server/internal/model"
	"server/pkg/consts"

	"github.com/redis/go-redis/v9"
)

// 从hot中获取房间信息
func getRoomFromHot(roomID int64) (*model.Room, error) {
	room := &model.Room{}
	data, err := svc.rds.Get(svc.ctx, fmt.Sprintf(consts.KeyFormatRoom, roomID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get room from redis error: %w", err)
	}
	err = json.Unmarshal([]byte(data), room)
	if err != nil {
		return nil, fmt.Errorf("unmarshal room from json error: %w", err)
	}
	return room, nil
}

// 保存房间信息到hot
func saveRoomToHot(room *model.Room) error {
	data, err := json.Marshal(room)
	if err != nil {
		return fmt.Errorf("marshal room to json error: %w", err)
	}
	if err := svc.rds.Set(svc.ctx, fmt.Sprintf(consts.KeyFormatRoom, room.ID), data, 0).Err(); err != nil {
		return fmt.Errorf("save room to redis error: %w", err)
	}
	return nil
}

func dismissRoomInHot(roomID int64) error {
	if err := svc.rds.Del(svc.ctx, fmt.Sprintf(consts.KeyFormatRoom, roomID)).Err(); err != nil {
		return fmt.Errorf("dismiss room in redis error: %w", err)
	}
	return nil
}

func CreateRoom(uid string, roomType consts.RoomType, mode consts.GameMode, name string) (*model.Room, error) {
	maxSeats := mode.GetMaxSeats()
	room := &model.Room{
		OwnerID:   uid,
		RoomType:  roomType,
		GameMode:  mode,
		Name:      name,
		Seats:     make([]*model.SeatInfo, 0, maxSeats),
		Bussiness: &model.RoomBusiness{},
		Status:    consts.RoomStatus_Waiting,
	}
	for i := range maxSeats {
		room.Seats = append(room.Seats, &model.SeatInfo{
			SeatID:    int32(i),
			Status:    consts.SeatStatus_Empty,
			Bussiness: &model.SeatBussiness{},
		})
	}

	host, err := getUserFromHot(uid)
	if err != nil {
		return nil, err
	}
	if room.Name == "" {
		room.Name = fmt.Sprintf("玩家%s的房间", host.Nickname)
	}
	room.Seats[0].UID = host.UID
	room.Seats[0].Status = consts.SeatStatus_On
	room.Seats[0].Nickname = host.Nickname
	room.Seats[0].IconURL = host.IconURL
	room.Seats[0].Online = true

	if err := svc.db.Create(room).Error; err != nil {
		return nil, err
	}
	if err := saveRoomToHot(room); err != nil {
		return nil, err
	}
	host.RoomID = room.ID
	if err := saveUserToHot(host); err != nil {
		return nil, err
	}
	return room, nil
}

func JoinRoom(RoomID int64, uid string) (roomInfo *model.Room, err error) {
	room, err := getRoomFromHot(RoomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, fmt.Errorf("room not found")
	}
	if room.Status != consts.RoomStatus_Waiting {
		return nil, fmt.Errorf("room not in waiting status")
	}
	var seat *model.SeatInfo
	for _, s := range room.Seats {
		if s.Status == consts.SeatStatus_Empty {
			seat = s
			break
		}
	}
	if seat == nil {
		return nil, fmt.Errorf("all seats are full")
	}
	user, err := getUserFromHot(uid)
	if err != nil {
		return nil, err
	}
	seat.UID = user.UID
	seat.Status = consts.SeatStatus_On
	seat.Nickname = user.Nickname
	seat.IconURL = user.IconURL
	seat.Online = true
	if err := saveRoomToHot(room); err != nil {
		return nil, err
	}
	user.RoomID = RoomID
	if err := saveUserToHot(user); err != nil {
		return nil, err
	}
	svc.Push(consts.ROOM_INFO, ConverToPbRoom(room), room.GetUids("")...)
	return room, nil
}

func ExitRoom(uid string) (*model.Room, error) {
	user, err := getUserFromHot(uid)
	if err != nil {
		return nil, err
	}
	if user.RoomID == 0 {
		return nil, fmt.Errorf("user not in room")
	}

	room, err := getRoomFromHot(user.RoomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, fmt.Errorf("room not found")
	}
	seat := room.GetSeatByUID(uid)
	for _, s := range room.Seats {
		if s.UID == uid {
			if room.Status != consts.RoomStatus_Playing {
				s.UID = ""
				s.Status = consts.SeatStatus_Empty
				s.Nickname = ""
				s.IconURL = ""
				s.Ready = false
				s.Online = false
				s.Bussiness = &model.SeatBussiness{}
			} else {
				s.Status = consts.SeatStatus_Exit
			}
			seat = s
			break
		}
	}
	if seat == nil {
		return nil, fmt.Errorf("seat not found")
	}
	if room.GetUserCount() == 0 {
		room.Status = consts.RoomStatus_Dismiss
		if err := svc.db.Model(&model.Room{}).Where("id = ?", room.ID).Update("status", consts.RoomStatus_Dismiss).Error; err != nil {
			return nil, err
		}
		if err := dismissRoomInHot(room.ID); err != nil {
			return nil, err
		}
	} else {
		if room.OwnerID == uid {
			for _, s := range room.Seats {
				if s.Status == consts.SeatStatus_On {
					room.OwnerID = s.UID
					break
				}
			}
		}
		if err := saveRoomToHot(room); err != nil {
			return nil, err
		}
	}
	user.RoomID = 0
	if err := saveUserToHot(user); err != nil {
		return nil, err
	}
	svc.Push(consts.ROOM_INFO, ConverToPbRoom(room), room.GetUids("")...)
	return room, nil
}

func ReadyGame(RoomID int64, seatID int32, uid string, r bool) (roomInfo *model.Room, err error) {
	room, err := getRoomFromHot(RoomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, fmt.Errorf("room not found")
	}
	if seatID < 0 || seatID >= int32(len(room.Seats)) {
		return nil, fmt.Errorf("seat id out of range")
	}
	var seat = room.Seats[seatID]
	if seat.UID != uid {
		return nil, fmt.Errorf("seat uid not match")
	}
	seat.Ready = r
	if room.TotalReady() {
		room.GameStart()
	}
	if err := saveRoomToHot(room); err != nil {
		return nil, err
	}
	svc.Push(consts.ROOM_INFO, ConverToPbRoom(room), room.GetUids("")...)
	return room, nil
}
