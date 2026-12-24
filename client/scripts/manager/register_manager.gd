extends Node


var icon_names:Array[String] = [
	IconUtil.PARK_WAVE,
	IconUtil.DAZED,
	IconUtil.CAFE_COCOA,
	IconUtil.HAPPY,
	IconUtil.POUT,
	IconUtil.STARRY_SURPRISE,
	IconUtil.PEACE_WINK,
	IconUtil.SLEEPY,
	IconUtil.SNOW_SCARF,
]
# 选中的头像序号
var selected_icon_index = -1
# Called every frame. 'delta' is the elapsed time since the previous frame.
func reset_icon() -> void:
	selected_icon_index = -1
	
func select_icon(index: int) -> void:
	if index<0 or index>=icon_names.size():
		return
	selected_icon_index = index

func get_selected_icon_name() -> String:
	if selected_icon_index<0:
		return ""
	return icon_names[selected_icon_index]

# 注册请求
func register(req:RegisterRequest)->void:
	Network.send_http_request(ApiRoute.REGISTER,req.to_json())
