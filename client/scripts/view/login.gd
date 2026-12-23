extends Control

@onready var uid_input: LineEdit = $Panel/FormCenter/FormColumn/UidInput
@onready var password_input: LineEdit = $Panel/FormCenter/FormColumn/PasswordInput
@onready var login_button: Button = $Panel/FormCenter/FormColumn/ButtonRow/LoginButton
@onready var to_register_button: Button = $Panel/FormCenter/FormColumn/ButtonRow/ToRegisterButton
@onready var password_show_button: Button = $Panel/FormCenter/FormColumn/PasswordInput/ShowButton



# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	login_button.pressed.connect(_on_login_pressed)
	to_register_button.pressed.connect(_to_register)
	password_show_button.toggled.connect(_on_password_show_toggled)

func _on_login_pressed()-> void:
	LoginManager.login(uid_input.text,password_input.text)

func _on_password_show_toggled(toggled_on: bool)-> void:
	password_input.secret = not toggled_on

func _to_register()->void:
	get_tree().change_scene_to_file(ResPath.SCENE_REGISTER)
