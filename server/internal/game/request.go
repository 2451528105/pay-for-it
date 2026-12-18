package game

import (
	"context"
	"fmt"
	"server/internal/pb"
	"server/pkg/ws"
	"sync"

	"golang.org/x/time/rate"
)

// 请求事件
type requsetEvent struct {
	c    *ws.Connection
	data *pb.InputMessage
}

// 用户请求管理器
type UserRequestManager struct {
	requestHandler func(event *requsetEvent) //用户请求处理方法
	requestQueues  sync.Map                  //用户请求队列
	limiters       sync.Map                  //用户请求限流器
	ctxs           sync.Map                  //用户上下文
	cancels        sync.Map                  //用户取消函数
}

// 新建用户请求管理器
func NewUserRequestManager(requestHandler func(event *requsetEvent)) *UserRequestManager {
	return &UserRequestManager{
		requestHandler: requestHandler,
	}
}

func (u *UserRequestManager) Go(uid string, event *requsetEvent) {
	//读取限流器，都不到就存储一个大小为10 每秒加5的令牌桶
	limiter, _ := u.limiters.LoadOrStore(uid, rate.NewLimiter(5, 10))
	if !limiter.(*rate.Limiter).Allow() {
		fmt.Println("玩家<", uid, "发送请求过多，触发限流")
		return
	}
	queue, _ := u.requestQueues.LoadOrStore(uid, make(chan *requsetEvent, 10))

	//第一次请求，启动协程处理队列中的请求
	if _, ok := u.ctxs.Load(uid); !ok {
		ctx, cancel := context.WithCancel(context.Background())
		u.ctxs.Store(uid, ctx)
		u.cancels.Store(uid, cancel)

		go func() {
			defer func() {
				close(queue.(chan *requsetEvent))
				u.ctxs.Delete(uid)
				u.cancels.Delete(uid)
				u.requestQueues.Delete(uid)
				u.limiters.Delete(uid)
			}()
			for {
				select {
				case <-ctx.Done():
					fmt.Println("玩家<", uid, ">上下文关闭")
					return
				case e := <-queue.(chan *requsetEvent):
					u.requestHandler(e)
				}
			}
		}()
	}
	select {
	case queue.(chan *requsetEvent) <- event:
	default:
		fmt.Println("玩家<", uid, "消息队列已满，触发限流")
	}
}
