package internal

import (
	"server/internal/game"
	"server/internal/handler"
	"server/pkg/consts"
	"time"
)

func Start(startAt time.Time) error {
	//创建游戏实例
	g := game.NewGame()

	//注册路由
	g.RegisterRoute(consts.LOGIN, game.Handler(handler.Login))
	g.RegisterRoute(consts.CREATE_ROOM, game.Handler(handler.CreateRoom))
	g.RegisterRoute(consts.JOIN_ROOM, game.Handler(handler.JoinRoom))
	g.RegisterRoute(consts.EXIT_ROOM, game.Handler(handler.ExitRoom))

	//启动游戏实例
	if err := g.Start(); err != nil {
		return err
	}
	return nil
}
