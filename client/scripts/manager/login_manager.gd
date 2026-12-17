extends Node
var _login_sent := false
# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	net.message_ws_connected.connect(_login)


# Called every frame. 'delta' is the elapsed time since the previous frame.

func connect_to_server(input_uid:String)->void:
	PlayerInfo.set_uid(input_uid)
	_login_sent=false
	net.connect_to_server(input_uid,Config.server_host,Config.server_port)
	
func _login()->void:
	if _login_sent:
		return
	_login_sent = true
	var msg :=CommonInputMessage.new()
	var header:=msg.new_header()
	
	pass
