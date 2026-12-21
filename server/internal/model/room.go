package model

type Room struct {
	ID     int64
	UIDs   []string
	Seats  []*SeatInfo
	Global *RoomGlobalInfo
}

type RoomGlobalInfo struct {
}
