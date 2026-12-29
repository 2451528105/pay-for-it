package consts

type WsRoute string

const (
	LOGIN_GAME  WsRoute = "login_game"
	CREATE_ROOM WsRoute = "create_room"
	JOIN_ROOM   WsRoute = "join_room"
	EXIT_ROOM   WsRoute = "exit_room"
	READY       WsRoute = "ready"
	RoomInfo    WsRoute = "room_info"
)

const (
	MsgTypePush  = 1 //主推
	MsgTypeReply = 2 //响应
)

type ApiRoute string

const (
	LOGIN    ApiRoute = "/login"
	REGISTER ApiRoute = "/register"
)
