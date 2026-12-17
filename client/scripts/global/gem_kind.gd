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
	Kind.HEALTH: preload("res://images/gem_health_green.png"),
	Kind.MIND: preload("res://images/gem_mind_yellow.png"),
	Kind.SKILL: preload("res://images/gem_skill_blue.png"),
	Kind.COGNITION: preload("res://images/gem_cognition_purple.png"),
	Kind.SOCIAL: preload("res://images/gem_social_pink.png"),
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
