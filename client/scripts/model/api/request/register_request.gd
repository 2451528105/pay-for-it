class_name RegisterRequest
extends Resource

var uid := ""
var password := ""
var nickname := ""
var email := ""
var sex := ""
var icon_url := ""

func to_json() -> String:
	return JSON.stringify({
		"uid":uid,
		"password":password,
		"nickname":nickname,
		"email":email,
		"sex":sex,
		"icon_url":icon_url,
	})
