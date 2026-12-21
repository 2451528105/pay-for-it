package game

import (
	"fmt"
	"server/internal/pb"
	"server/pkg/consts"
	"server/pkg/ws"
	"time"

	"google.golang.org/protobuf/proto"
)

// 单次客户端请求的读写上下文
type Context interface {
	Seq() uint64
	UID() string
	Route() string
	MsgID() string
	Timestamp() int64
	Version() string
	Cost() time.Duration
	OKResp(...proto.Message)
	ErrResp(consts.Errcode, ...string)
	Push(route consts.WsRoute, data proto.Message, uids ...string)
}

var _ Context = (*defaultContext)(nil)

type defaultContext struct {
	g          *Game
	req        *pb.InputMessage
	connection *ws.Connection
	createTime int64
}

func newDefaultContext(g *Game, c *ws.Connection, req *pb.InputMessage) *defaultContext {
	return &defaultContext{
		g:          g,
		connection: c,
		req:        req,
		createTime: time.Now().UnixMilli(),
	}
}

func (d *defaultContext) Seq() uint64 {
	return d.req.GetHeader().GetSeq()
}

func (d *defaultContext) UID() string {
	return d.req.GetHeader().GetUid()
}

func (d *defaultContext) Route() string {
	return d.req.GetRoute()
}

func (d *defaultContext) MsgID() string {
	return d.req.GetHeader().GetMessageId()
}

func (d *defaultContext) Timestamp() int64 {
	return d.req.GetHeader().GetTimestamp()
}

func (d *defaultContext) Version() string {
	return d.req.GetHeader().GetVersion()
}

func (d *defaultContext) Cost() time.Duration {
	return time.Millisecond * time.Duration(time.Now().UnixMilli()-d.createTime)
}

func (d *defaultContext) OKResp(msg ...proto.Message) {
	if d == nil {
		fmt.Println("context is nil")
		return
	}
	op := &pb.OutputMessage{
		Header: &pb.Header{
			Seq:       d.Seq(),
			Uid:       d.UID(),
			MessageId: d.MsgID(),
			Timestamp: d.Timestamp(),
			Version:   d.Version(),
		},
		Route:     d.Route(),
		MsgType:   consts.MsgTypeReply,
		ErrorCode: string(consts.Success),
	}
	if len(msg) > 0 {
		data, _ := proto.Marshal(msg[0])
		op.Body = data
	}
	bytes, _ := proto.Marshal(op)
	d.g.SendMessage(d.UID(), bytes)
	fmt.Println("[Response] success! ", op.String(), "cost:", time.Now().UnixMilli()-d.createTime)
}

func (d *defaultContext) ErrResp(code consts.Errcode, msg ...string) {
	if d == nil {
		fmt.Println("context is nil")
		return
	}
	op := &pb.OutputMessage{
		Header: &pb.Header{
			Seq:       d.Seq(),
			Uid:       d.UID(),
			MessageId: d.MsgID(),
			Timestamp: d.Timestamp(),
			Version:   d.Version(),
		},
		Route:     d.Route(),
		MsgType:   consts.MsgTypeReply,
		ErrorCode: string(code),
	}
	if len(msg) > 0 {
		op.ErrorMessage = msg[0]
	}
	bytes, _ := proto.Marshal(op)
	d.g.SendMessage(d.UID(), bytes)
	fmt.Println("[Response] Error! ", op.String(), "cost:", time.Now().UnixMilli()-d.createTime)
}

func (d *defaultContext) Push(route consts.WsRoute, data proto.Message, uids ...string) {
	if d == nil {
		fmt.Println("context is nil")
		return
	}
	if len(uids) <= 0 {
		fmt.Println("[Push]广播列表为空")
		return
	}
	body, _ := proto.Marshal(data)
	for _, uid := range uids {
		op := &pb.OutputMessage{
			Header: &pb.Header{
				Uid:       uid,
				Version:   d.Version(),
				Timestamp: time.Now().UnixMilli(),
			},
			MsgType:   consts.MsgTypePush,
			ErrorCode: string(consts.Success),
			Route:     string(route),
			Body:      body,
		}
		bytes, _ := proto.Marshal(op)
		d.g.SendMessage(uid, bytes)
	}
	fmt.Println("[Push] Success!", data, "uids:", uids, "cost:", d.Cost())
}
