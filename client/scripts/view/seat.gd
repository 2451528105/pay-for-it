class_name Seat
extends Control

var ready_to_play :=false
var is_self := false
var ready_color := "83ff81"
var unready_color := "ffffff33"
var self_unready_color := "ffb69163"
@onready var panel: Panel = $Panel
@onready var icon: TextureRect = $PlayerRow/Icon
@onready var icon_frame: TextureRect = $PlayerRow/Icon/Frame
@onready var nickname: Label = $PlayerRow/Nickname
@onready var ready_icon: TextureRect = $PlayerRow/Ready
# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	ready_icon.modulate.a=0.0
	is_self = false
	ready_to_play =false
	panel.self_modulate = Color(unready_color)

	
func ready_set(r:bool)->void:
	ready_to_play = r
	ready_icon.modulate.a = 1.0 if ready_to_play else 0.0
	var c := ""
	c=self_unready_color if is_self else unready_color
	panel.self_modulate = Color(ready_color)if ready_to_play else Color(c)
	
func self_set(b:bool)->void:
	is_self = b
	if !ready_to_play:
		panel.self_modulate=Color(self_unready_color) if is_self else Color(unready_color)

func info_set(b:bool,s:SeatData)->void:
	if b :
		icon.modulate.a=1.0
		nickname.modulate.a=1.0 
		nickname.text=s.nickname
		if s.icon_url.is_empty():
			icon.texture=null
		else:
			icon.texture = IconUtil.ICON_RES.get(s.icon_url) as Texture
	else:
		icon.modulate.a=0
		icon.texture=null
		nickname.modulate.a=0
		nickname.text=""

func apply_data(data:SeatData)->void:
	if not data.occupied:
		_init_seat()
	else:
		ready_set(data.ready)
		self_set(data.uid==PlayerInfo.uid)
		info_set(true,data)
		
func _init_seat()->void:
	ready_set(false)
	self_set(false)
	info_set(false,null)
	
	
