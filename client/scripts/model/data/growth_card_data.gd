class_name GrowthCardData
extends Resource

@export var title:String = ""	#标题
@export_multiline var tip: String = ""	#描述
@export var art_path: String	#插画
@export var value_kind: GemKindUtil.Kind 	#价值类型
@export var point: int 	#
@export var level:GemKindUtil.Grow_Card_Level	#成长卡等级

@export_group("费用")
@export var cost_health:int
@export var cost_mind:int
@export var cost_skill:int
@export var cost_cognition:int
@export var cost_social:int

func get_costs() ->Dictionary:
	var result := {}
	_put_cost(result,GemKindUtil.Kind.HEALTH,cost_health)
	_put_cost(result,GemKindUtil.Kind.MIND,cost_mind)
	_put_cost(result,GemKindUtil.Kind.SKILL,cost_skill)
	_put_cost(result,GemKindUtil.Kind.COGNITION,cost_cognition)
	_put_cost(result,GemKindUtil.Kind.SOCIAL,cost_social)
	return result


func _put_cost(result:Dictionary,kind:GemKindUtil.Kind,amount:int)->void:
	result[kind] = amount


func _to_string() -> String:
	return "GrowthCardData(title=%s, tip=%s, art_path=%s, point=%d, value_kind=%s, level=%s, costs={HEALTH:%d,MIND:%d,SKILL:%d,COGNITION:%d,SOCIAL:%d})" % [
		title, tip, art_path,point,
		GemKindUtil.Kind.keys()[value_kind],
		GemKindUtil.Grow_Card_Level.keys()[level],
		cost_health, cost_mind, cost_skill, cost_cognition, cost_social
	]
