class_name LoginHandler
extends Node
func _ready()->void:
	Network.register_ws_handler(WsRoute.LOGIN_GAME,_on_login_game,ServerMessageLoginGameResponse)
	Network.register_http_handler(ApiRoute.LOGIN,_on_login,LoginResponse)
	Network.register_http_handler(ApiRoute.REGISTER,_on_register,RegisterResponse)

# ws登录游戏请求处理方法
func _on_login_game(response:ServerMessageLoginGameResponse) -> void:
	print(PlayerInfo.uid, "登录成功。回复内容：", response)
	if response.get_user_info()!=null:
		PlayerInfo.apply_user_info(response.get_user_info())
	if response.get_room_info()!=null:
		RoomManager.apply_info(response.get_room_info())
		get_tree().change_scene_to_file(ResPath.SCENE_ROOM)
	else:
		get_tree().change_scene_to_file(ResPath.SCENE_LOBBY)

# http登录请求处理方法
func _on_login(resp:LoginResponse) -> void:
	PlayerInfo.set_uid(resp.uid)
	PlayerInfo.apply_token(resp.token,resp.token_expire)
	LoginManager.connect_to_server()

# http注册请求处理方法
func _on_register(resp:RegisterResponse) -> void:
	PlayerInfo.set_uid(resp.uid)
	PlayerInfo.apply_token(resp.token,resp.token_expire)
	LoginManager.connect_to_server()
