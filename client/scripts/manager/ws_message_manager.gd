extends Node

var _handlers:={}
var _login_handler:=LoginHandler.new()
var _room_handler:=RoomHandler.new()
# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	net.message_received.connect(_on_packet)
	_handlers = {
		WsRoute.LOGIN:_login_handler.on_login,
		WsRoute.CREATE_ROOM:_room_handler.on_create_room,
		WsRoute.ENTER_ROOM:_room_handler.on_enter_room,
		WsRoute.EXIT_ROOM:_room_handler.on_exit_room,
	}


func _on_packet(packet:PackedByteArray) -> void:
	var msg:=CommonOutputMessage.new()
	var err:=msg.from_bytes(packet)
	if err != ProtoCoreUtils.ProtobufError.NO_ERRORS:
		push_error("包解析失败： %s" % err)
		return
	if msg.get_error_code()!="":
		push_error(msg.get_error_message())
		return
	var route :=msg.get_route()
	if not _handlers.has(route):
		push_error("位置路由： %s" % route)
		return
	_handlers[route].call(msg.get_body())
