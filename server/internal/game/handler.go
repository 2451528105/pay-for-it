package game

import "fmt"

func (g *Game) HandleByteMessage(msg []byte) {
	fmt.Println("ws收到二进制信息")
}
func (g *Game) HandleTextMessage(msg string) {
	fmt.Println("ws收到文本信息")

}
func (g *Game) HandleDisconnect(uid string) {
	fmt.Println("ws处理玩家<", uid, ">断开连接逻辑")
}
