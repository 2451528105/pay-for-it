package internal

import (
	"server/internal/game"
	"server/internal/handler/ws"
	"server/pkg/consts"
	"time"
)

func Start(startAt time.Time) error {
	//创建游戏实例
	g := game.NewGame()
	g.SetHandleDisconnect(ws.Disconnect)
	//注册路由
	g.RegisterWsRoute(consts.LOGIN_GAME, game.Handler(ws.LoginGame))
	g.RegisterWsRoute(consts.CREATE_ROOM, game.Handler(ws.CreateRoom))
	g.RegisterWsRoute(consts.JOIN_ROOM, game.Handler(ws.JoinRoom))
	g.RegisterWsRoute(consts.EXIT_ROOM, game.Handler(ws.ExitRoom))
	g.RegisterWsRoute(consts.READY, game.Handler(ws.ReadyGame))

	//启动游戏实例
	if err := g.Start(); err != nil {
		return err
	}
	return nil
}
