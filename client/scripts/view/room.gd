class_name Room
extends Control

var seats: Array[Seat] = []

func _ready() -> void:
	seats = [$Panel/SeatBottom,$Panel/SeatLeft,$Panel/SeatTop,$Panel/SeatRight]
	refresh_seats()
	
func get_local_seat_index(server_seat_id:int)->int:
	return (server_seat_id-PlayerInfo.seat_id+4)%4

func refresh_seats()->void:
	for server_id in RoomManager.seats.size():
		var local_idx :=get_local_seat_index(server_id)
		seats[local_idx].apply_data(RoomManager.seats[server_id])
