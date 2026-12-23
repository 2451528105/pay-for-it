class_name RegisterResponse
extends Resource

var uid := ""
var token := ""
var token_expire := 0

func from_dict(data:Dictionary)->void:
	uid = str(data.get("uid",""))
	token = str(data.get("token",""))
	token_expire = int(data.get("token_expire",0))
