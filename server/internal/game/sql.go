package game

import (
	"context"
	"errors"
	"fmt"
	"server/internal/config"
	"server/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPgsqlClient() (db *gorm.DB, err error) {
	dsn := fmt.Sprintf(
		"host=%s  port=%d dbname=%s user=%s password=%s sslmode=disable",
		config.Cfg.Postgres.Host, config.Cfg.Postgres.Port,
		config.Cfg.Postgres.DBname, config.Cfg.Postgres.User,
		config.Cfg.Postgres.Password)
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, model.AutoMigrate(db)
}

func NewRedisClient() (redis.UniversalClient, error) {
	rds := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:      []string{config.Cfg.Redis.Addr},
		ClientName: config.Cfg.Redis.ClientName,
		Username:   config.Cfg.Redis.Username,
		Password:   config.Cfg.Redis.Password,
		DB:         config.Cfg.Redis.DB,
	})
	if err := rds.Ping(context.Background()).Err(); err != nil {
		return nil, errors.New("redis ping failed")
	}
	return rds, nil
}
