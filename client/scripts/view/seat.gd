class_name Seat
extends Control

var ready_to_play :=false
var is_self := false
var ready_color := Color("6ed454")
var unready_color := Color("ffffff")
var self_unready_color := Color("ff6668")
var panel_style_box_flat:StyleBoxFlat
@onready var panel: Panel = $Panel
@onready var icon: TextureRect = $PlayerRow/Icon
@onready var icon_frame: TextureRect = $PlayerRow/Icon/Frame
@onready var icon_offline: TextureRect = $PlayerRow/Icon/Offline
@onready var nickname: Label = $PlayerRow/Nickname
@onready var ready_icon: TextureRect = $PlayerRow/Ready

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	ready_icon.modulate.a=0.0
	is_self = false
	ready_to_play =false
	panel_style_box_flat = panel.get_theme_stylebox("panel").duplicate() as StyleBoxFlat
	_set_panel_color(unready_color)

# 准备设置
func ready_set(r:bool)->void:
	ready_to_play = r
	ready_icon.modulate.a = 1.0 if ready_to_play else 0.0
	var unready_c := self_unready_color if is_self else unready_color
	var final_c := ready_color if ready_to_play else unready_c
	_set_panel_color(final_c)

# 是否为自己设置
func self_set(b:bool)->void:
	is_self = b
	var c := self_unready_color if is_self else unready_color
	if ready_to_play:
		c = ready_color
	_set_panel_color(c)	

# 信息设置
func info_set(b:bool,s:SeatData)->void:
	if b :
		icon.modulate.a=1.0
		icon_offline.modulate.a= 0.0 if s.online else 1.0
		nickname.modulate.a=1.0 
		nickname.text=s.nickname
		if s.icon_url.is_empty():
			icon.texture=null
		else:
			icon.texture = IconUtil.ICON_RES.get(s.icon_url) as Texture
	else:
		icon.modulate.a=0
		icon.texture=null
		icon_offline.modulate.a= 0.0
		nickname.modulate.a=0
		nickname.text=""

# 赋值信息
func apply_data(data:SeatData)->void:
	if data.is_empty():
		_init_seat()
	else:
		ready_set(data.ready)
		self_set(data.uid==PlayerInfo.uid)
		info_set(true,data)

# 初始化座位
func _init_seat()->void:
	ready_set(false)
	self_set(false)
	info_set(false,null)
	
func _set_panel_color(color:Color)->void:
	panel_style_box_flat.border_color = color
	panel.add_theme_stylebox_override("panel",panel_style_box_flat)
