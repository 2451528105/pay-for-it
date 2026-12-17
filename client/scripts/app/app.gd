extends Node

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	add_child(LoginHandler.new())
	add_child(RoomHandler.new())
