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

const (
	heartbeat_period = 30
)

type Game struct {
	nodeID    string
	ip        string
	version   string
	routes    sync.Map            //路由
	sessions  sync.Map            //用户链接
	wsServer  *ws.WebsocketServer // ws服务
	netServer *http.Server        //网络服务
	urm       *UserRequestManager //用户请求管理器
}

func NewGame() *Game {
	return &Game{
		nodeID:   tools.RandStr(6),
		version:  consts.Version,
		wsServer: ws.NewWebsocketServer(),
	}
}

func (g *Game) Start() (err error) {

	g.wsServer.HandleByteMessage(g.HandleByteMessage)
	g.wsServer.HandleTextMessage(g.HandleTextMessage)
	g.wsServer.HandleDisconnect(g.HandleDisconnect)
	g.ip, err = tools.GetLocalIP()
	if err != nil {
		return err
	}
	fmt.Println("nodeID:", g.nodeID)
	fmt.Println("ip:", g.ip)

	//初始化用户请求管理器
	g.urm = NewUserRequestManager(g.processUserRequest)

	mux := http.NewServeMux()

	//初始化websocket服务路由
	if err := g.initWSMux(mux); err != nil {
		return err
	}

	//初始化websocket服务路由
	if err := initHttpMux(mux); err != nil {
		return err
	}

	//启动网络服务
	if err := g.startupNetServer(mux); err != nil {
		return err
	}
	return nil
}

// 初始化ws路由
func (g *Game) initWSMux(mux *http.ServeMux) (err error) {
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
			oldConn.(*ws.Connection).Close(websocket.StatusServiceRestart, "玩家<"+uid+">ws重连")
			g.sessions.Delete(uid)
		}

		//保存玩家新连接会话
		newConnection := ws.NewConnection(conn)
		newConnection.Keys["uid"] = uid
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
				g.wsServer.OnByteMessage(newConnection, msg)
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
func (g *Game) startupNetServer(mux *http.ServeMux) (err error) {
	g.netServer = &http.Server{
		Addr:    ":1209",
		Handler: mux,
	}
	return g.netServer.ListenAndServe()
}

// 从路由表分发请求到具体业务处理器
func (g *Game) processUserRequest(event *requsetEvent) {
	if event == nil || event.data == nil {
		return
	}
	key := GetFullRoute(event.data.GetHeader().GetVersion(), event.data.GetRoute())
	handler, ok := g.routes.Load(key)
	if !ok {
		fmt.Println("请求路由未找到：", handler)
	}
	if err := handler.(MessageHandler)(g, event.c, event.data); err != nil {
		fmt.Println("请求处理报错：", err)
	}
}

// 登记路由
func (g *Game) RegisterRoute(route string, handler MessageHandler) {
	key := GetFullRoute(consts.Version, route)
	g.routes.Store(key, handler)
}
