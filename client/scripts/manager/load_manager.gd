extends Node

signal progress_changed(value:float,tip:String)
signal load_finished
var _running := false

func start_load() -> void:
	if _running:
		return
	_running=true
	_fake_load()
	
	
func _fake_load()->void:
	var tip:="加载中..."
	for i in range(0,101):
		progress_changed.emit(float(i),tip)
		await  get_tree().create_timer(0.03).timeout
	_running=false
	load_finished.emit()
