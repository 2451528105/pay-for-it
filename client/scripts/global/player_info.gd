extends Node

var uid :=""
var nickname := ""
var icon_url := ""
var sex := ""
var email := ""
var room_id := 0
var seat_id := 0
var token := ""
var token_expire := 0

func apply_user_info(info: ServerMessageUserInfo)->void:
	uid = info.get_uid()
	nickname = info.get_nickname()
	sex = info.get_sex()
	email = info.get_email()
	icon_url = info.get_icon_url()
	room_id = info.get_room_id()
	
	
func apply_token(input_token:String,input_token_expire:int)->void:
	token = input_token
	token_expire = input_token_expire

func set_uid(input_uid :String)->void:
	uid=input_uid
