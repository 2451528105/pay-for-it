package model

type User struct {
	UID            string `gorm:"primaryKey" json:"uid" redis:"uid"`
	Nickname       string `json:"nickname" redis:"nickname"`
	Email          string `json:"email" redis:"email"`
	Sex            string `json:"sex" redis:"sex"`
	IconURL        string `json:"icon_url" redis:"icon_url"`
	PasswordHash   string `json:"password_hash" redis:"-"`
	RoomID         int64  `gorm:"-" json:"room_id" redis:"room_id"`
	Token          string `json:"token" redis:"-"`
	TokenExpire    int64  `json:"token_expire" redis:"-"`
	Online         bool   `gorm:"-" json:"online" redis:"online"`
	LastOnlineTime int64  `gorm:"-" json:"last_online_time" redis:"last_online_time"`
}
