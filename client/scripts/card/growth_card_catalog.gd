extends Node

const DATA_PATHS:={
	GemKindUtil.Grow_Card_Level.LOW: "res://data/growth_cards_low.json",
	GemKindUtil.Grow_Card_Level.MEDIUM: "res://data/growth_cards_medium.json",
	GemKindUtil.Grow_Card_Level.HIGH: "res://data/growth_cards_high.json",
}
var _pools: Dictionary = {
	GemKindUtil.Grow_Card_Level.LOW:{},
	GemKindUtil.Grow_Card_Level.MEDIUM:{},
	GemKindUtil.Grow_Card_Level.HIGH:{},
}

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	load_all()

# 加载所有卡片数据
func load_all()->void:
	for level in _pools:
		_pools[level] = {}
	for level in DATA_PATHS:
		_load_pool(level,DATA_PATHS[level])


	
func _load_pool(level: GemKindUtil.Grow_Card_Level,path:String) -> void:
	var text:=FileAccess.get_file_as_string(path)
	var raw:Variant = JSON.parse_string(text)
	if typeof(raw)!=TYPE_DICTIONARY:
		push_error("growth_cards.json 格式错误")
		return
	for id in raw:
		_pools[level][id] = _from_dict(raw[id])
		print(id, " -> ", _pools[level][id])
		
# 加载单个卡片数据		
func _from_dict(d:Dictionary)->GrowthCardData:
	var data :=GrowthCardData.new()
	data.title = d.get("title","")
	data.tip = d.get("tip","")
	data.art_path = d.get("art_path","")
	data.value_kind = GemKindUtil.Kind[d.get("value_kind")]
	data.level = GemKindUtil.Grow_Card_Level[d.get("level")]
	data.point = int(d.get("point",0))
	var costs:Dictionary = d.get("costs",{})
	data.cost_health = int(costs.get("HEALTH",0))
	data.cost_mind = int(costs.get("MIND",0))
	data.cost_skill = int(costs.get("SKILL",0))
	data.cost_cognition = int(costs.get("COGNITION",0))
	data.cost_social = int(costs.get("SOCIAL",0))
	
	return data
	
	
func get_card(code:String,level: GemKindUtil.Grow_Card_Level)->GrowthCardData:
	var pool:Dictionary = _pools.get(level,{})
	return pool.get(code)
