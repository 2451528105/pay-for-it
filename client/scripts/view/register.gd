extends Control

@onready var uid_input: LineEdit = $Panel/FormCenter/FormColumn/UidInput
@onready var nickname_input: LineEdit = $Panel/FormCenter/FormColumn/NicknameInput

@onready var password_input: LineEdit = $Panel/FormCenter/FormColumn/PasswordInput
@onready var password_confirm_input: LineEdit = $Panel/FormCenter/FormColumn/PasswordConfirmInput

@onready var sex_input: LineEdit = $Panel/FormCenter/FormColumn/SexInput
@onready var email_input: LineEdit = $Panel/FormCenter/FormColumn/EmailInput

@onready var register_button: Button = $Panel/FormCenter/FormColumn/ButtonRow/RegisterButton
@onready var to_login_button: Button = $Panel/FormCenter/FormColumn/ButtonRow/ToLoginButton

@onready var password_show_button: Button = $Panel/FormCenter/FormColumn/PasswordInput/ShowButton
@onready var password_confirm_show_button: Button = $Panel/FormCenter/FormColumn/PasswordConfirmInput/ShowButton


# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	register_button.pressed.connect(_on_register_pressed)
	to_login_button.pressed.connect(_to_login)
	password_show_button.toggled.connect(_on_password_show_toggled)
	password_confirm_show_button.toggled.connect(_on_password_confirm_show_toggled)

func _on_register_pressed()-> void:
	if uid_input.text=="":
		print("用户id不能为空")
		return 
	if nickname_input.text=="":
		print("用户名不能为空")
		return 
	if sex_input.text=="":
		print("性别不能为空")
		return 
	if email_input.text=="":
		print("邮箱不能为空")
		return 
	if password_input.text=="":
		print("密码不能为空")
		return 
	if password_input.text!=password_confirm_input.text:
		print("两次输入的密码不一致")
		return 
	var req :=RegisterRequest.new()
	req.uid=uid_input.text
	req.nickname=nickname_input.text
	req.email=email_input.text
	req.sex=sex_input.text
	req.password=password_input.text
	RegisterManager.register(req)
	

func _to_login()->void:
	get_tree().change_scene_to_file(ResPath.SCENE_LOGIN)


func _on_password_show_toggled(toggled_on: bool)-> void:
	password_input.secret = not toggled_on
	
	
func _on_password_confirm_show_toggled(toggled_on: bool)-> void:
	password_confirm_input.secret = not toggled_on
