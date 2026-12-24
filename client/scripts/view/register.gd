extends Control

@onready var uid_input: LineEdit = $Panel/FormRow/UserBase/UidInput
@onready var nickname_input: LineEdit = $Panel/FormRow/UserBase/NicknameInput

@onready var password_input: LineEdit = $Panel/FormRow/UserBase/PasswordInput
@onready var password_confirm_input: LineEdit = $Panel/FormRow/UserBase/PasswordConfirmInput

@onready var sex_input: LineEdit = $Panel/FormRow/UserBase/SexInput
@onready var email_input: LineEdit = $Panel/FormRow/UserBase/EmailInput

@onready var register_button: Button = $Panel/FormRow/UserBase/ButtonRow/RegisterButton
@onready var to_login_button: Button = $Panel/FormRow/UserBase/ButtonRow/ToLoginButton

@onready var password_show_button: Button = $Panel/FormRow/UserBase/PasswordInput/ShowButton
@onready var password_confirm_show_button: Button = $Panel/FormRow/UserBase/PasswordConfirmInput/ShowButton
@onready var icon_list:GridContainer = $Panel/FormRow/IconChoice/IconList

var icon_buttons: Array[TextureButton] = []

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	register_button.pressed.connect(_on_register_pressed)
	to_login_button.pressed.connect(_to_login)
	password_show_button.toggled.connect(_on_password_show_toggled)
	password_confirm_show_button.toggled.connect(_on_password_confirm_show_toggled)
	_init_icon_buttons()

func _init_icon_buttons() -> void:
	RegisterManager.reset_icon()
	icon_buttons.clear()
	for child in icon_list.get_children():
		if child is TextureButton:
			icon_buttons.append(child)
	for i in icon_buttons.size():
		var icon_name:=RegisterManager.icon_names[i]
		icon_buttons[i].texture_normal = IconUtil.ICON_RES[icon_name]
		icon_buttons[i].texture_pressed = IconUtil.ICON_RES[icon_name]
		icon_buttons[i].pressed.connect(_on_icon_pressed.bind(i))
	_refresh_icon_selection()
		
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
	if RegisterManager.selected_icon_index<0:
		print("请选择头像")
		return 
	var req :=RegisterRequest.new()
	req.uid=uid_input.text
	req.nickname=nickname_input.text
	req.email=email_input.text
	req.sex=sex_input.text
	req.password=password_input.text
	req.icon_url = RegisterManager.get_selected_icon_name()
	RegisterManager.register(req)
	

func _to_login()->void:
	get_tree().change_scene_to_file(ResPath.SCENE_LOGIN)


func _on_password_show_toggled(toggled_on: bool)-> void:
	password_input.secret = not toggled_on
	
	
func _on_password_confirm_show_toggled(toggled_on: bool)-> void:
	password_confirm_input.secret = not toggled_on


func _on_icon_pressed(idx:int)->void:
	RegisterManager.select_icon(idx)
	_refresh_icon_selection()
	
	
func _refresh_icon_selection() -> void:
	for i in icon_buttons.size():
		var frame := icon_buttons[i].get_node("Frame") as TextureRect
		frame.modulate.a = 1 if i == RegisterManager.selected_icon_index else 0
	
