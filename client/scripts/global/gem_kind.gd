class_name GemKindUtil
extends RefCounted

#宝石枚举
enum Kind{
	HEALTH,#健康
	MIND,#心态
	SKILL,#技能
	COGNITION,#认知
	SOCIAL,#人缘
}

const ICONS := {
	Kind.HEALTH: preload(ResPath.GEM_HEALTH),
	Kind.MIND: preload(ResPath.GEM_MIND),
	Kind.SKILL: preload(ResPath.GEM_SKILL),
	Kind.COGNITION: preload(ResPath.GEM_COGNITION),
	Kind.SOCIAL: preload(ResPath.GEM_SOCIAL),
}

#成长卡等级
enum Grow_Card_Level{
	LOW,
	MEDIUM,
	HIGH,
}

const CARD_LEVEL_BACKGROUNDS := {
	Grow_Card_Level.LOW: preload("res://resources/styleboxes/growth_card_low.tres"),
	Grow_Card_Level.MEDIUM: preload("res://resources/styleboxes/growth_card_medium.tres"),
	Grow_Card_Level.HIGH: preload("res://resources/styleboxes/growth_card_high.tres"),
}
