package game

import (
	"context"
	"fmt"
	"net/http"
	"server/pkg/consts"
	"server/pkg/tools"
	"server/pkg/ws"
	"sync"
	"time"

	"github.com/coder/websocket"
)

var g *Game

type Game struct {
	nodeID    string
	ip        string
	version   string
	sessions  sync.Map            //用户链接
	wsServer  *ws.WebsocketServer // ws服务
	netServer *http.Server        //网络服务
}

func Init() (err error) {
	//初始化节点id,获取本地ip
	g = &Game{
		nodeID:   tools.RandStr(6),
		version:  consts.Version,
		wsServer: ws.NewWebsocketServer(),
	}
	g.wsServer.HandleByteMessage(g.HandleByteMessage)
	g.wsServer.HandleTextMessage(g.HandleTextMessage)
	g.wsServer.HandleDisconnect(g.HandleDisconnect)
	g.ip, err = tools.GetLocalIP()
	if err != nil {
		return err
	}
	fmt.Println("nodeID:", g.nodeID)
	fmt.Println("ip:", g.ip)

	mux := http.NewServeMux()

	//初始化websocket服务路由
	if err := initWSMux(mux); err != nil {
		return err
	}

	//初始化websocket服务路由
	if err := initHttpMux(mux); err != nil {
		return err
	}

	//启动网络服务
	if err := startupNetServer(mux); err != nil {
		return err
	}
	return nil
}

// 初始化ws路由
func initWSMux(mux *http.ServeMux) (err error) {

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		//ws连接时获取连接的玩家uid
		uid := r.URL.Query().Get("uid")
		if uid == "" {
			fmt.Println("非法ws连接，缺少uid")
			return
		}
		fmt.Println("检测到玩家<" + uid + ">请求接入ws连接...")
		//尝试升级连接为长连接
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			fmt.Println("玩家<", uid, ">ws连接失败：", err)
			return
		}

		//关闭并删除玩家的旧连接会话
		if oldConn, ok := g.sessions.Load(uid); ok {
			oldConn.(connection).conn.Close(websocket.StatusServiceRestart, "玩家<"+uid+">ws重连")
			g.sessions.Delete(uid)
		}

		//保存玩家新连接会话
		newConnection := connection{
			conn: conn,
		}
		g.sessions.Store(uid, newConnection)
		fmt.Println("玩家<" + uid + ">ws连接成功接入...")
		//连接结束时的后处理：关闭并删除连接

		//发送心跳
		go func() {
			ctx := r.Context()
			ticker := time.NewTicker(heartbeat_period * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
					tickErr := conn.Ping(pingCtx)
					cancel()
					if tickErr != nil {
						conn.Close(websocket.StatusGoingAway, "玩家<"+uid+">心跳超时")
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()

		defer func() {
			conn.Close(websocket.StatusNormalClosure, "ws服务结束")
			g.sessions.Delete(uid)
			g.wsServer.OnDisconnect(uid)
		}()

		//监听消息
		for {
			msgType, msg, err := conn.Read(r.Context())
			if err != nil {
				fmt.Println("玩家<"+uid+">ws连接断开：", err)
				return
			}
			if msgType == websocket.MessageText {
				g.wsServer.OnTextMessage(string(msg))
			} else {
				g.wsServer.OnByteMessage(msg)
			}
		}
	})
	return nil
}

// 初始化http路由
func initHttpMux(mux *http.ServeMux) (err error) {
	return nil
}

// 启动网络服务
func startupNetServer(mux *http.ServeMux) (err error) {
	g.netServer = &http.Server{
		Addr:    ":1209",
		Handler: mux,
	}
	return g.netServer.ListenAndServe()
}
