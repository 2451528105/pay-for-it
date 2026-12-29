package consts

type RoomType string

const (
	RoomType_Custome RoomType = "CUSTOM" //自定义
	RoomType_Match   RoomType = "MATCH"  //匹配
	RoomType_Rank    RoomType = "RANK"   //排位
)

type GameMode string

const (
	GameMode_Battle GameMode = "BATTLE" //1v1
	GameMode_Three  GameMode = "THREE"  //3人局
	GameMode_Four   GameMode = "FOUR"   //4人局
)

func (gm *GameMode) GetMaxSeats() int {
	switch *gm {
	case GameMode_Battle:
		return 2
	case GameMode_Three:
		return 3
	case GameMode_Four:
		return 4
	}
	return 0
}

type SeatStatus string

const (
	SeatStatus_Empty  SeatStatus = "EMPTY"  //空座位
	SeatStatus_On     SeatStatus = "ON"     //在座位上
	SeatStatus_Exit   SeatStatus = "EXIT"   //退出座位
	SeatStatus_Escape SeatStatus = "ESCAPE" //逃跑
)

type RoomStatus string

const (
	RoomStatus_Waiting RoomStatus = "WAITING"   //等待中
	RoomStatus_Playing RoomStatus = "PLAYING"   //游戏中
	RoomStatus_Settle  RoomStatus = "SETTLE"    //结算中
	RoomStatus_Dismiss RoomStatus = "DISMISSED" //已解散
)
