extends Node
var _login_sent := false
# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	Net.message_ws_connected.connect(_login)



func connect_to_server(input_uid:String)->void:
	PlayerInfo.set_uid(input_uid)
	_login_sent=false
	Net.connect_to_server(input_uid,NetConfig.server_host,NetConfig.server_port)

func _login()->void:
	if _login_sent:
		return
	_login_sent = true
	Network.send_request(WsRoute.LOGIN,ClientMessageLoginGameRequest.new().to_bytes())
	pass
