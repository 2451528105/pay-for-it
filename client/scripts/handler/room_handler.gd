class_name RoomHandler
extends Node
func _ready()->void:
	Network.register_ws_handler(WsRoute.CREATE_ROOM,on_create_room,ServerMessageCreateRoomResponse)
	Network.register_ws_handler(WsRoute.JOIN_ROOM,on_join_room,ServerMessageJoinRoomResponse)
	Network.register_ws_handler(WsRoute.EXIT_ROOM,on_exit_room,ServerMessageExitRoomResponse)
	Network.register_ws_handler(WsRoute.READY,on_ready,ServerMessageReadyResponse)
	Network.register_ws_handler(WsRoute.ROOM_INFO,on_room_info,ServerMessageRoomInfo)
	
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
	var info :=response.get_room_info()
	if info == null:
		push_error("加入房间成功，但 room_info 为空")
		return
	RoomManager.apply_info(info)
	get_tree().change_scene_to_file(ResPath.SCENE_ROOM)
	
	
func on_exit_room(response: ServerMessageExitRoomResponse) -> void:
	print(PlayerInfo.uid, "退出房间成功。回复内容：", response)
	PlayerInfo.seat_id=-1
	PlayerInfo.room_id=0
	get_tree().change_scene_to_file(ResPath.SCENE_LOBBY)
	

func on_ready(response: ServerMessageReadyResponse) -> void:
	print(PlayerInfo.uid, "收到准备回复",response)

func on_room_info(room_info:ServerMessageRoomInfo) -> void:
	RoomManager.update_info(room_info)
	var room:=get_tree().current_scene as Room
	if room:
		room.refresh_room()
