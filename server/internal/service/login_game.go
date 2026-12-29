package service

import (
	"server/internal/model"

	"github.com/redis/go-redis/v9"
)

func LoginGame(uid string) (*model.User, *model.Room, error) {
	//从redis中获取用户信息
	user, err := getUserFromHot(uid)
	//如果redis中没有，则从数据库中获取
	if err == redis.Nil {
		user = &model.User{}
		if err = svc.db.Where("uid=?", uid).First(user).Error; err != nil {
			//如果也没有就返回错误
			return nil, nil, err
		}
	}
	if err != nil {
		return nil, nil, err
	}
	user.Online = true
	if err = saveUserToHot(user); err != nil {
		return nil, nil, err
	}
	room, err := getRoomFromHot(user.RoomID)
	if err != nil {
		return nil, nil, err
	}
	return user, room, nil
}
