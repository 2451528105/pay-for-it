package service

import (
	"context"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var svc *Service = &Service{}

type Service struct {
	ctx    context.Context
	cancel context.CancelFunc
	db     *gorm.DB
	rds    redis.UniversalClient
}

func Init(db *gorm.DB, rds redis.UniversalClient) {
	svc.db = db
	svc.rds = rds
	svc.ctx, svc.cancel = context.WithCancel(context.Background())
}
