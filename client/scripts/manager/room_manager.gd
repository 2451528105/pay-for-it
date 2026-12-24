extends Node


var seats: Array[SeatData] = []
func create_room()->void:
	var req := ClientMessageCreateRoomRequest.new()
	req.set_game_mode(GameConfig.game_mode_four)
	req.set_room_type(GameConfig.room_type_custom)
	Network.send_ws_request(WsRoute.CREATE_ROOM,req.to_bytes())

func send_ready(is_ready:bool)->void:
	var req := ClientMessageReadyRequest.new()
	req.set_ready(is_ready)
	Network.send_ws_request(WsRoute.READY,req.to_bytes())

func apply_info(info:ServerMessageRoomInfo)->void:
	PlayerInfo.room_id = info.get_room_id()
	PlayerInfo.seat_id = -1
	seats.clear()
	for i in 4:
		seats.append(SeatData.new())
	for seat_info in info.get_seats_info():
		var seat_id := int(seat_info.get_seat_id())
		if seat_id<0 or seat_id>=seats.size():
			continue
		var data :=seats[seat_id]
		data.uid = seat_info.get_uid()
		data.nickname = seat_info.get_nickname()
		data.icon_url = seat_info.get_icon_url()
		data.ready = seat_info.get_ready()
		data.occupied = true
		if data.uid==PlayerInfo.uid:
			PlayerInfo.seat_id = seat_id
