extends Control

@onready var tip: Label = $Label
@onready var bar: ProgressBar = $ProgressBar

const NEXT_SCENE := "res://scenes/lobby.tscn"

func _ready()->void:
	bar.min_value=0
	bar.max_value=100
	bar.value=0
	load_manager.progress_changed.connect(_on_progress)
	load_manager.load_finished.connect(_on_finished)
	load_manager.start_load()
	
	
func _on_progress(value:float,text:String)->void:
	bar.value = value
	tip.text = text
	
func _on_finished()->void:
	tip.text = "加载完成"
	get_tree().change_scene_to_file(NEXT_SCENE)
