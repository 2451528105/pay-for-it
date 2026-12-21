package game

import (
	"errors"
	"fmt"
	"server/internal/pb"
	"server/pkg/ws"

	"google.golang.org/protobuf/proto"
)

type (
	MessageHandler func(g *Game, s *ws.Connection, msg *pb.InputMessage) error // 游戏消息处理器
)

func (g *Game) HandleByteMessage(c *ws.Connection, msg []byte) {
	fmt.Println("ws收到二进制信息")
	var data pb.InputMessage
	if err := proto.Unmarshal(msg, &data); err != nil {
		fmt.Println("用户请求序列化失败：", err)
		return
	}
	uid, ok := c.Keys["uid"]
	if !ok || data.GetHeader().GetUid() != uid {
		fmt.Printf("非法请求, 传入的Uid与会话绑定的uid不匹配, 传入uid: %s, 会话绑定uid: %s", data.GetHeader().GetUid(), uid)
		return
	}
	g.urm.Go(uid.(string), &requsetEvent{
		c:    c,
		data: &data,
	})

}
func (g *Game) HandleTextMessage(msg string) {
	fmt.Println("ws收到文本信息,服务暂时无法处理无法处理...")

}
func (g *Game) HandleDisconnect(uid string) {
	fmt.Println("ws处理玩家<", uid, ">断开连接逻辑")
}

func GetFullRoute(version, route string) string {
	return fmt.Sprintf("%s:%s", version, route)
}

func Handler[I any](fn func(Context, *I)) MessageHandler {
	return func(g *Game, c *ws.Connection, msg *pb.InputMessage) error {
		ctx := newDefaultContext(g, c, msg)
		var in I
		if len(msg.GetBody()) > 0 {
			// if err := Unmarshal(msg.GetBody(), &in); err != nil {
			// 	fmt.Println("玩家请求body解析失败,header:" + msg.GetHeader().String())
			// 	return nil
			// }
			var v any = &in
			pm, ok := v.(proto.Message)
			if !ok {
				fmt.Println("can't unmarshal to a value that not implements proto.Buffer")
				return nil
			}
			proto.Unmarshal(msg.GetBody(), pm)
		}
		fmt.Println("收到玩家请求：" + msg.GetHeader().String())
		fn(ctx, &in)
		return nil
	}
}

// Unmarshal 解码
func Unmarshal(data []byte, v any) error {
	msg, ok := v.(proto.Message)
	if !ok {
		return errors.New("can't unmarshal to a value that not implements proto.Buffer")
	}

	return proto.Unmarshal(data, msg)
}
