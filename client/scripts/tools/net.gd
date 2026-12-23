extends Node
#连接状态枚举
enum ws_status_kind{
	UNINIT,#未初始化
	CONNECTING,#连接中
	OPEN,#连接成功
	CLOSED,#关闭
}

var _http_route := ""

var _socket:=WebSocketPeer.new()
var _http:=HTTPRequest.new()
var ws_status  = ws_status_kind.UNINIT
signal http_completed(route: String, result: int,code: int,body:PackedByteArray)
signal message_received(packet:PackedByteArray)
signal message_ws_connected()

func _ready() -> void:
	add_child(_http)
	_http.request_completed.connect(_on_http_completed)

func _process(delta: float) -> void:
	if ws_status == ws_status_kind.CLOSED || ws_status == ws_status_kind.UNINIT:
		return
	_socket.poll()
	match _socket.get_ready_state():
		WebSocketPeer.STATE_OPEN:
			if ws_status != ws_status_kind.OPEN:
				ws_status = ws_status_kind.OPEN
				message_ws_connected.emit()
			_handle_packages()
		WebSocketPeer.STATE_CLOSED:
			ws_status = ws_status_kind.CLOSED
			print("ws连接失败：",_socket.get_close_code(),_socket.get_close_reason())
			
# 发起ws连接
func connect_to_server(uid:String,host:String,port:int,token:String)->Error:
	var url:="ws://%s:%d/ws?uid=%s&token=%s" % [host,port,uid,token]
	var err := _socket.connect_to_url(url)
	if err==OK:
		ws_status = ws_status_kind.CONNECTING
	return err

# 处理请求
func _handle_packages()->void:
	while _socket.get_available_packet_count()>0:
		message_received.emit(_socket.get_packet())

# 发送ws请求
func send_ws_package(packet:PackedByteArray)->Error:
	if ws_status !=ws_status_kind.OPEN:
		push_error("ws未连接...")
		return ERR_CONNECTION_ERROR
	var err :=_socket.send(packet)
	if err != OK:
		push_error("ws发送失败：%s" % err)
	return err

# 发送http请求
func send_http_package(route:String,url:String,body:String)-> Error:
	_http_route = route
	return _http.request(
		url,
		["Content-Type:application/json"],
		HTTPClient.METHOD_POST,
		body
	)

# 收到http回复
func _on_http_completed(result: int,code:int,_headers:PackedStringArray,body:PackedByteArray)->void:
	var route :=_http_route
	_http_route = ""
	print("http完成 route=", route, " result=", result, " code=", code, " body=", body.get_string_from_utf8())
	http_completed.emit(route,result,code,body)
	
