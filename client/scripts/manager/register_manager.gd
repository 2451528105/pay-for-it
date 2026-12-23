extends Node



# Called every frame. 'delta' is the elapsed time since the previous frame.
func register(req:RegisterRequest)->void:
	Network.send_http_request(ApiRoute.REGISTER,req.to_json())
