extends Node

var _seq:int = 0
var _ws_handlers:={}
var _http_handlers:={}

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	Net.message_received.connect(_on_ws_packet)
	Net.http_completed.connect(_on_http_response)

# 收到ws包
func _on_ws_packet(packet:PackedByteArray) -> void:
	var msg:=CommonOutputMessage.new()
	var err:=msg.from_bytes(packet)
	if err != ProtoCoreUtils.ProtobufError.NO_ERRORS:
		push_error("包解析失败： %s" % err)
		return
	if msg.get_error_code() != WsError.Success:
		push_error(msg.get_error_message())
		return
	var route :=msg.get_route()
	if not _ws_handlers.has(route):
		push_error("未知路由： %s" % route)
		return
	_ws_handlers[route].call(msg.get_body())

# 收到http回复
func _on_http_response(http_route: String,result: int,code: int,body:PackedByteArray)->void:
	print("Network收到http route=", http_route, " result=", result, " code=", code)
	if result != HTTPRequest.RESULT_SUCCESS or code !=200:
		push_error("http请求失败 route:%s,result:%s,code:%s"% [http_route,result,code])
		print("http请求失败 route:%s,result:%s,code:%s"% [http_route,result,code])
		return
	if not _http_handlers.has(http_route):
		push_error("未知路由：%s"% http_route)
		return
	_http_handlers[http_route].call(body)
	
# 发送ws请求
func send_ws_request(route:String,body: PackedByteArray)->void:
	_seq +=1
	var msg:=CommonInputMessage.new()
	var header :=msg.new_header()
	header.set_seq(_seq)
	header.set_uid(PlayerInfo.uid)
	header.set_timestamp(int(Time.get_unix_time_from_system()*1000))
	header.set_version(NetConfig.version)
	header.set_game_code(NetConfig.game_code)
	msg.set_body(body)
	msg.set_route(route)
	Net.send_ws_package(msg.to_bytes())

func send_http_request(route:String,body: String)->void:
	var url:="http://%s:%d%s" % [NetConfig.server_host,NetConfig.server_port,route]
	Net.send_http_package(route,url,body)

# 注册ws路由
func register_ws_handler(route: String,handler:Callable,msg_type:GDScript)->void:
	if _ws_handlers.has(route):
		push_error("路由已注册:%s" % route)
		return
	_ws_handlers[route]=func(body:PackedByteArray)->void:
		var msg = msg_type.new()
		var err:int = msg.from_bytes(body)
		if err!=ProtoCoreUtils.ProtobufError.NO_ERRORS:
			push_error("回包解析失败 %s:%s"%[route,err])
			return
		handler.call(msg)

# 注册http路由
func register_http_handler(route: String,handler:Callable,msg_type:GDScript)->void:
	if _http_handlers.has(route):
		push_error("路由已注册:%s" % route)
		return
	_http_handlers[route]=func(body:PackedByteArray)->void:
		var data = JSON.parse_string(body.get_string_from_utf8())
		if typeof(data)!=TYPE_DICTIONARY:
			push_error("http回包解析失败 %s" % route)
			return
		var msg = msg_type.new()
		msg.from_dict(data)
		handler.call(msg)	
		
		
