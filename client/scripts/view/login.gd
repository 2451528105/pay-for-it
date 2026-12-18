extends Control

@onready var uid_input: LineEdit = $Panel/UidInput
@onready var login_button:Button = $Panel/LoginButton
# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	login_button.pressed.connect(_on_login_pressed)
	pass # Replace with function body.

func _on_login_pressed()-> void:
	LoginManager.connect_to_server(uid_input.text)
