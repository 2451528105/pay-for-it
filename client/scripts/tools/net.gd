extends Node
#连接状态枚举
enum ws_status_kind{
	UNINIT,#未初始化
	CONNECTING,#连接中
	OPEN,#连接成功
	CLOSED,#关闭
}
var socket:=WebSocketPeer.new()
var ws_status  = ws_status_kind.UNINIT
signal message_received(packet:PackedByteArray)
signal message_ws_connected()


	
	
func _process(delta: float) -> void:
	if ws_status == ws_status_kind.CLOSED || ws_status == ws_status_kind.UNINIT:
		return
	socket.poll()
	match socket.get_ready_state():
		WebSocketPeer.STATE_OPEN:
			if ws_status != ws_status_kind.OPEN:
				ws_status = ws_status_kind.OPEN
				message_ws_connected.emit()
			_handle_packages()
		WebSocketPeer.STATE_CLOSED:
			ws_status = ws_status_kind.CLOSED
			print("ws连接失败：",socket.get_close_code(),socket.get_close_reason())
			
# 发起ws连接
func connect_to_server(uid:String,host:String,port:int)->Error:
	var url:="ws://%s:%d/ws?uid=%s" % [host,port,uid]
	var err := socket.connect_to_url(url)
	if err==OK:
		ws_status = ws_status_kind.CONNECTING
	return err

# 处理请求
func _handle_packages()->void:
	while socket.get_available_packet_count()>0:
		message_received.emit(socket.get_packet())


# 发送请求
func send_package(packet:PackedByteArray)->Error:
	if ws_status !=ws_status_kind.OPEN:
		push_error("ws未连接...")
		return ERR_CONNECTION_ERROR
	var err :=socket.send(packet)
	if err != OK:
		push_error("ws发送失败：%s" % err)
	return err
