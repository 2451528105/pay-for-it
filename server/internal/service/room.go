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

func CreateRoom(uid string, roomType consts.RoomType, mode consts.GameMode, name string) (*model.Room, error) {
	room := &model.Room{
		OwnerID:   uid,
		RoomType:  roomType,
		GameMode:  mode,
		Name:      name,
		Seats:     make([]*model.SeatInfo, 0),
		Bussiness: &model.RoomBusiness{},
		Status:    consts.RoomStatus_Waiting,
	}

	host, err := getUserFromHot(uid)
	if err != nil {
		return nil, err
	}
	if room.Name == "" {
		room.Name = fmt.Sprintf("玩家%s的房间", host.Nickname)
	}
	hostSeatInfo := model.SeatInfo{
		UID:       host.UID,
		SeatID:    0,
		Nickname:  host.Nickname,
		IconURL:   host.IconURL,
		Ready:     false,
		Status:    consts.SeatStatus_On,
		Bussiness: &model.SeatBussiness{},
	}
	room.Seats = append(room.Seats, &hostSeatInfo)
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
