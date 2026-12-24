package service

import (
	"encoding/json"
	"fmt"
	"server/internal/model"
	"server/pkg/consts"

	"github.com/redis/go-redis/v9"
)

func getUserFromHot(uid string) (*model.User, error) {
	var user = &model.User{}
	data, err := svc.rds.Get(svc.ctx, fmt.Sprintf(consts.KeyFormatUser, uid)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user from redis error: %w", err)
	}
	err = json.Unmarshal([]byte(data), user)
	if err != nil {
		return nil, fmt.Errorf("unmarshal user from json error: %w", err)
	}
	return user, nil
}

func saveUserToHot(user *model.User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal user to json error: %w", err)
	}
	if err := svc.rds.Set(svc.ctx, fmt.Sprintf(consts.KeyFormatUser, user.UID), data, 0).Err(); err != nil {
		return fmt.Errorf("save user to redis error: %w", err)
	}
	return nil
}
