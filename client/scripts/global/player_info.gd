extends Node

var uid :=""
var nickname := ""
var avatar := ""

func apply(info: ServerMessagePlayerInfo)->void:
	uid = info.get_uid()
	nickname = info.get_nickname()
	avatar = info.get_avatar()
	
func set_uid(input_uid :String)->void:
	uid=input_uid
