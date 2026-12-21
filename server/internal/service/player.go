package service

import (
	"fmt"
	"server/internal/model"
	"server/pkg/consts"
)

func getUserFromHot(uid string) (*model.User, error) {
	var user model.User
	if err := svc.rds.HGetAll(svc.ctx, fmt.Sprintf(consts.KeyFormatUser, uid)).Scan(&user); err != nil {
		return nil, fmt.Errorf("get player base data error: %w", err)
	}
	if user.UID == "" {
		return nil, nil
	}
	return &user, nil
}

func saveUserFromHot(user *model.User) error {
	if err := svc.rds.HSet(svc.ctx, fmt.Sprintf(consts.KeyFormatUser, user.UID), user).Err(); err != nil {
		return err
	}
	return nil
}
