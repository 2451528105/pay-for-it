extends Panel

@export var data:GrowthCardData

@onready var _title:Label = $MarginContainer/VBoxContainer/Head/Title
@onready var _value_icon:TextureRect = $MarginContainer/VBoxContainer/Head/Value
@onready var _art:TextureRect = $MarginContainer/VBoxContainer/Art
@onready var _tip:Label = $MarginContainer/VBoxContainer/Tip
@onready var _point:Label = $MarginContainer/VBoxContainer/Head/PointSlot/Point


@onready var _cost_nodes := {
	GemKindUtil.Kind.HEALTH:$MarginContainer/VBoxContainer/Price/Health,
	GemKindUtil.Kind.MIND:$MarginContainer/VBoxContainer/Price/Mind,
	GemKindUtil.Kind.SKILL:$MarginContainer/VBoxContainer/Price/Skill,
	GemKindUtil.Kind.COGNITION:$MarginContainer/VBoxContainer/Price/Cognition,
	GemKindUtil.Kind.SOCIAL:$MarginContainer/VBoxContainer/Price/Social,
}


func apply_data()->void:
	if data == null:
		push_error("卡牌数据data为空")
		return
	if data.art_path.is_empty():
		push_error("卡牌数据data中art_path为空")
		return
	_title.text = data.title
	_tip.text = data.tip
	_point.text = str(data.point)
	_point.visible = data.point>0

	
	
	_art.texture = load(data.art_path)
	_value_icon.texture = GemKindUtil.ICONS[data.value_kind]
	var sb: StyleBox = GemKindUtil.CARD_LEVEL_BACKGROUNDS[data.level]
	add_theme_stylebox_override("panel",sb.duplicate())
	_apply_costs()

func _apply_costs()-> void:
	var costs:=data.get_costs()
	for kind in _cost_nodes:
		var row: HBoxContainer = _cost_nodes[kind]
		var amount:int = int(costs.get(kind,0))
		row.visible = amount!=0
		if amount>0:
			row.get_node("TextureRect").texture = GemKindUtil.ICONS[kind]
			row.get_node("Label").text = str(amount)
				
