class_name RoomHandler
extends Node
func _ready()->void:
	Network.register_handler(WsRoute.CREATE_ROOM,on_create_room,ServerMessageCreateRoomResponse)
	Network.register_handler(WsRoute.JOIN_ROOM,on_join_room,ServerMessageJoinRoomResponse)
	Network.register_handler(WsRoute.EXIT_ROOM,on_exit_room,ServerMessageExitRoomResponse)
func on_create_room(response: ServerMessageCreateRoomResponse) -> void:
	print(PlayerInfo.uid, "创建房间成功。回复内容：", response)
	
func on_join_room(response: ServerMessageJoinRoomResponse) -> void:
	print(PlayerInfo.uid, "加入房间成功。回复内容：", response)
	
func on_exit_room(response: ServerMessageExitRoomResponse) -> void:
	print(PlayerInfo.uid, "离开房间成功。回复内容：", response)
