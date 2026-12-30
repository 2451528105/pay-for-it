package service

import (
	"encoding/json"
	"fmt"
	"server/internal/model"
	"server/pkg/consts"
)

func getUserFromHot(uid string) (*model.User, error) {
	var user = &model.User{}
	data, err := svc.rds.Get(svc.ctx, fmt.Sprintf(consts.KeyFormatUser, uid)).Bytes()
	if err != nil {
		return nil, err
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

func deleteUserFromHot(uid string) error {
	if err := svc.rds.Del(svc.ctx, fmt.Sprintf(consts.KeyFormatUser, uid)).Err(); err != nil {
		return fmt.Errorf("delete user from redis error: %w", err)
	}
	return nil
}
