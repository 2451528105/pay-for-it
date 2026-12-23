class_name LoginRequest
extends Resource

var uid := ""
var password := ""

func to_json() -> String:
	return JSON.stringify({
		"uid": uid,
		"password":password,
	})
