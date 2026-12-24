extends Control

@onready var create_button: Button = $Panel/FormCenter/FormColumn/CreateButton
@onready var join_button: Button = $Panel/FormCenter/FormColumn/JoinButton


func _ready()->void:
	create_button.pressed.connect(_on_create_room)
	join_button.pressed.connect(_on_join_room)
	
func _on_create_room()->void:
	RoomManager.create_room()

func _on_join_room()->void:
	pass
