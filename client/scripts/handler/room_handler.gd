class_name RoomHandler
extends Node
func _ready()->void:
	Network.register_ws_handler(WsRoute.CREATE_ROOM,on_create_room,ServerMessageCreateRoomResponse)
	Network.register_ws_handler(WsRoute.JOIN_ROOM,on_join_room,ServerMessageJoinRoomResponse)
	Network.register_ws_handler(WsRoute.EXIT_ROOM,on_exit_room,ServerMessageExitRoomResponse)
	
func on_create_room(response: ServerMessageCreateRoomResponse) -> void:
	print(PlayerInfo.uid, "创建房间成功。回复内容：", response)
	var info :=response.get_room_info()
	if info == null:
		push_error("创建房间成功，但 room_info 为空")
		return
	RoomManager.apply_info(info)
	get_tree().change_scene_to_file(ResPath.SCENE_ROOM)
	
	
func on_join_room(response: ServerMessageJoinRoomResponse) -> void:
	print(PlayerInfo.uid, "加入房间成功。回复内容：", response)
	
func on_exit_room(response: ServerMessageExitRoomResponse) -> void:
	print(PlayerInfo.uid, "离开房间成功。回复内容：", response)
