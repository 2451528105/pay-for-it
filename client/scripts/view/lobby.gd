extends Control

@onready var create_button: Button = $Panel/FormCenter/FormColumn/CreateButton
@onready var join_button: Button = $Panel/FormCenter/FormColumn/JoinButton
@onready var room_id_input: LineEdit = $Panel/FormCenter/FormColumn/RoomIdInput


func _ready()->void:
	create_button.pressed.connect(_on_create_room)
	join_button.pressed.connect(_on_join_room)
	
func _on_create_room()->void:
	RoomManager.create_room()

func _on_join_room()->void:
	var text := room_id_input.text.strip_edges()
	if not text.is_valid_int():
		push_error("房间号错误")
		return
	var room_id := int(text)
	if room_id<=0:
		push_error("房间号错误")
		return
	RoomManager.join_room(room_id)
