class_name SeatData
extends Resource

var uid := ""
var seat_id := 0
var nickname := ""
var icon_url := ""
var ready := false
var online := false
var status := GameConfig.seat_status_empty

func is_empty()->bool:
	return status == GameConfig.seat_status_empty
