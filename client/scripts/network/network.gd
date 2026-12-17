extends Node

var _seq:int = 0
var _handlers:={}

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	net.message_received.connect(_on_packet)
	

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
		push_error("未知路由： %s" % route)
		return
	_handlers[route].call(msg.get_body())
	
	
# 发送请求todo
func send_request(route:String,body: PackedByteArray)->void:
	_seq +=1
	var msg:=CommonInputMessage.new()
	var header :=msg.new_header()
	header.set_seq(_seq)
	header.set_uid(PlayerInfo.uid)


# 注册路由
func register_handler(route: String,handler:Callable,msg_type:GDScript)->void:
	if _handlers.has(route):
		push_error("路由已注册:%s" % route)
		return
	_handlers[route]=func(body:PackedByteArray)->void:
		var msg = msg_type.new()
		var err:int = msg.from_bytes(body)
		if err!=ProtoCoreUtils.ProtobufError.NO_ERRORS:
			push_error("回包解析失败 %s:%s"%[route,err])
			return
		handler.call(msg)
