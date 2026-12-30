package model

import "server/pkg/consts"

type SeatInfo struct {
	UID       string            `json:"uid" redis:"uid"`
	SeatID    int32             `json:"seat_id" redis:"seat_id"`
	Nickname  string            `json:"nickname" redis:"nickname"`
	IconURL   string            `json:"icon_url" redis:"icon_url"`
	Ready     bool              `json:"ready" redis:"ready"`
	Online    bool              `json:"online" redis:"online"`
	Status    consts.SeatStatus `json:"status" redis:"status"`
	Bussiness *SeatBussiness    `json:"bussiness" redis:"bussiness"`
}

type SeatBussiness struct {
}
