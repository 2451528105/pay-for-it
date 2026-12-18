class_name RoomHandler
extends Node
func _ready()->void:
	Network.register_handler(WsRoute.CREATE_ROOM,on_create_room,ServerMessageCreateRoomResponse)
	Network.register_handler(WsRoute.JOIN_ROOM,on_join_room,ServerMessageJoinRoomResponse)
	Network.register_handler(WsRoute.EXIT_ROOM,on_exit_room,ServerMessageExitRoomResponse)
func on_create_room(response: ServerMessageCreateRoomResponse) -> void:
	pass
	
func on_join_room(response: ServerMessageJoinRoomResponse) -> void:
	pass
	
func on_exit_room(response: ServerMessageExitRoomResponse) -> void:
	pass
