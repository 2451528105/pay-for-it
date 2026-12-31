package main

import (
	"fmt"
	"server/internal"
	"server/internal/config"
	"time"
)

func main() {
	fmt.Printf("启动游戏...\n")
	if err := config.Cfg.Init("config/config.yaml"); err != nil {
		fmt.Println("加载配置项出错：", err)
		panic(err)
	}
	fmt.Printf("启动游戏配置项成功：%v\n", *(config.Cfg.Postgres))
	if err := config.Cards.Init("data"); err != nil {
		fmt.Println("加载成长卡出错：", err)
		panic(err)
	}
	fmt.Printf("加载成长卡成功：low=%d medium=%d high=%d\n", len(config.Cards.Low), len(config.Cards.Medium), len(config.Cards.High))
	if err := internal.Start(time.Now()); err != nil {
		panic(err)
	}
}
