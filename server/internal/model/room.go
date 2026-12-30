package model

import "server/pkg/consts"

type Room struct {
	ID        int64             `gorm:"primaryKey" json:"id" redis:"id"`      // 房间ID
	Name      string            `json:"name" redis:"name"`                    // 房间名称
	OwnerID   string            `json:"owner_id" redis:"owner_id"`            // 房主ID
	RoomType  consts.RoomType   `json:"room_type" redis:"room_type"`          // 房间类型
	GameMode  consts.GameMode   `json:"game_mode" redis:"game_mode"`          // 游戏模式
	Status    consts.RoomStatus `json:"status" redis:"status"`                // 房间状态
	Seats     []*SeatInfo       `gorm:"-" json:"seats" redis:"seats"`         // 座位信息
	Bussiness *RoomBusiness     `gorm:"-" json:"bussiness" redis:"bussiness"` // 房间业务信息
}

type RoomBusiness struct {
}

func (r *Room) GetSeatByUID(uid string) *SeatInfo {
	for _, s := range r.Seats {
		if s.UID == uid {
			return s
		}
	}
	return nil
}

func (r *Room) GetUserCount() int {
	count := 0
	for _, s := range r.Seats {
		if s.UID != "" {
			count++
		}
	}
	return count
}

func (r *Room) GetUids(except string) []string {
	uids := make([]string, 0)
	for _, s := range r.Seats {
		if s.UID == "" || s.UID == except {
			continue
		}
		uids = append(uids, s.UID)
	}
	return uids
}
