extends Node
var _login_sent := false
# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	Net.message_ws_connected.connect(_login_game)

func connect_to_server()->void:
	_login_sent=false
	Net.connect_to_server(PlayerInfo.uid,NetConfig.server_host,NetConfig.server_port,PlayerInfo.token)

func _login_game()->void:
	if _login_sent:
		return
	_login_sent = true
	Network.send_ws_request(WsRoute.LOGIN_GAME,ClientMessageLoginGameRequest.new().to_bytes())


func login(input_uid:String,input_password:String)->void:
	var login_req:=LoginRequest.new()
	login_req.uid = input_uid
	login_req.password = input_password
	Network.send_http_request(ApiRoute.LOGIN,login_req.to_json())
