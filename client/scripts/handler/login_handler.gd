class_name LoginHandler
extends Node

func _ready()->void:
	Network.register_handler(WsRoute.LOGIN,on_login,ServerMessageLoginGameResponse)

func on_login(response:ServerMessageLoginGameResponse) -> void:
	print(PlayerInfo.uid, "登录成功。回复内容：", response)
