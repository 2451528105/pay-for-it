package game

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"server/internal/api_model"
	"server/internal/config"
	"server/internal/pb"
	"server/internal/service"
	"server/pkg/consts"
	"server/pkg/tools"
	"server/pkg/ws"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
)

const (
	heartbeat_period = 30
)

type Game struct {
	nodeID            string
	ip                string
	version           string
	routes            sync.Map            //路由
	sessions          sync.Map            //用户链接
	wsServer          *ws.WebsocketServer // ws服务
	netServer         *http.Server        //网络服务
	urm               *UserRequestManager //用户请求管理器
	orm               *gorm.DB
	rds               redis.UniversalClient
	disconnectHandler func(uid string)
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
	g.wsServer.HandleDisconnect(g.disconnectHandler)
	g.ip, err = tools.GetLocalIP()
	if err != nil {
		return err
	}
	fmt.Println("nodeID:", g.nodeID)
	fmt.Println("ip:", g.ip)

	//初始化用户请求管理器
	g.urm = NewUserRequestManager(g.processUserRequest)

	//初始化数据库
	g.orm, err = NewPgsqlClient()
	if err != nil {
		return err
	}
	//初始化redis
	g.rds, err = NewRedisClient()
	if err != nil {
		return err
	}
	service.Init(g.orm, g.rds, g.Push)

	g.runOfflineTimer()
	mux := http.NewServeMux()
	//初始化websocket服务路由
	g.initWSMux(mux)

	//初始化http服务路由
	initHttpMux(mux)

	//启动网络服务
	if err := g.startupNetServer(mux); err != nil {
		return err
	}
	return nil
}

// 初始化ws路由
func (g *Game) initWSMux(mux *http.ServeMux) {
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		//ws连接时获取连接的玩家uid
		uid := r.URL.Query().Get("uid")
		token := r.URL.Query().Get("token")
		fmt.Println("检测到玩家<" + uid + ">请求接入ws连接...")
		if err := service.CheckToken(uid, token); err != nil {
			fmt.Printf("token校验失败，err:%v\n", err)
			return
		}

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

		//连接结束时的后处理：关闭并删除连接
		defer func() {
			conn.Close(websocket.StatusNormalClosure, "ws服务结束")
			cur, ok := g.sessions.Load(uid)
			if ok && cur == newConnection {
				g.sessions.Delete(uid)
				g.wsServer.OnDisconnect(uid)
			}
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
}

// 初始化http路由
func initHttpMux(mux *http.ServeMux) {
	fmt.Println("MUX:", mux)
	mux.HandleFunc(string(consts.LOGIN), func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req api_model.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		resp, err := service.Login(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

	})
	mux.HandleFunc(string(consts.REGISTER), func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req api_model.RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		resp, err := service.Register(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

	})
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
func (g *Game) RegisterWsRoute(route consts.WsRoute, handler MessageHandler) {
	key := GetFullRoute(consts.Version, string(route))
	g.routes.Store(key, handler)
}

func (g *Game) SendMessage(uid string, data []byte) {
	c, ok := g.sessions.Load(uid)
	if !ok {
		fmt.Println("[SendMessage] failed,error:session not found,uid:", uid)
		return
	}
	if err := c.(*ws.Connection).SendBinary(data); err != nil {
		fmt.Printf("[SendMessage] failed,error:%v,uid:%s\n", err, uid)
	}
}

func (g *Game) SetHandleDisconnect(handler func(uid string)) {
	g.disconnectHandler = handler
}

func (g *Game) runOfflineTimer() {
	go func() {
		period := config.Cfg.Offline.CheckPeriod
		if period <= 0 {
			period = 5 * time.Second
		}
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		for range ticker.C {
			g.checkOffline()
		}
	}()

}

func (g *Game) checkOffline() {
	fmt.Println("checkOffline...", time.Now().Format("2006-01-02 15:04:05"))
	service.CheckOffline()
}

func (g *Game) Push(route consts.WsRoute, data proto.Message, uids ...string) {
	if len(uids) <= 0 {
		fmt.Println("[Push]广播列表为空")
		return
	}
	body, _ := proto.Marshal(data)
	for _, uid := range uids {
		op := &pb.OutputMessage{
			Header: &pb.Header{
				Uid:       uid,
				Version:   g.version,
				Timestamp: time.Now().UnixMilli(),
			},
			MsgType:   consts.MsgTypePush,
			ErrorCode: string(consts.Success),
			Route:     string(route),
			Body:      body,
		}
		bytes, _ := proto.Marshal(op)
		g.SendMessage(uid, bytes)
	}
	fmt.Println("[Push] Success!", data, "uids:", uids)
}
