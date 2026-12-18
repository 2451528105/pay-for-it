class_name LoginHandler
extends Node

func _ready()->void:
	Network.register_handler(WsRoute.LOGIN,on_login,ServerMessageLoginGameResponse)

func on_login(response:ServerMessageLoginGameResponse) -> void:
	pass
