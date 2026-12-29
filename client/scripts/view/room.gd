class_name Room
extends Control

var seats: Array[Seat] = []

@onready var ready_button:CheckButton = $Panel/ReadyButton
@onready var exit_button:Button = $Panel/ExitButton

func _ready() -> void:
	ready_button.toggled.connect(_on_ready_button_toggled)
	exit_button.pressed.connect(_on_exit_button_pressed)
	seats = [$Panel/SeatBottom,$Panel/SeatLeft,$Panel/SeatTop,$Panel/SeatRight]
	refresh_room()
	
	
func get_local_seat_index(server_seat_id:int)->int:
	return (server_seat_id-PlayerInfo.seat_id+4)%4

func refresh_room()->void:
	refresh_seats()
	refresh_global()
	
func refresh_seats()->void:
	for server_id in RoomManager.seats.size():
		var local_idx :=get_local_seat_index(server_id)
		seats[local_idx].apply_data(RoomManager.seats[server_id])

func refresh_global()->void:
	pass

func _on_ready_button_toggled(b:bool) -> void:
	RoomManager.send_ready(b)
func _on_exit_button_pressed() -> void:
	RoomManager.exit_room()
