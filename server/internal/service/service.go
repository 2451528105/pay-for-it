package service

import (
	"context"
	"server/pkg/consts"

	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
)

var svc *Service = &Service{}

type Service struct {
	ctx    context.Context
	cancel context.CancelFunc
	db     *gorm.DB
	rds    redis.UniversalClient
	Push   func(route consts.WsRoute, data proto.Message, uids ...string)
}

func Init(db *gorm.DB, rds redis.UniversalClient, push func(route consts.WsRoute, data proto.Message, uids ...string)) {
	svc.db = db
	svc.rds = rds
	svc.Push = push
	svc.ctx, svc.cancel = context.WithCancel(context.Background())

}
