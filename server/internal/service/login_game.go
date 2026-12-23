package service

import "server/internal/model"

func LoginGame(uid string) (*model.User, error) {
	//从redis中获取用户信息
	user, err := getUserFromHot(uid)
	if err != nil {
		return nil, err
	}
	//如果有，设置在线状态为true
	if user != nil {
		user.Online = true
		if err = saveUserToHot(user); err != nil {
			return nil, err
		}
		return user, nil
	}
	//如果没有就从数据库中读取
	user = &model.User{}
	if err = svc.db.Where("uid=?", uid).First(user).Error; err != nil {
		//如果也没有就返回错误
		return nil, err
	}
	user.Online = true
	if err = saveUserToHot(user); err != nil {
		return nil, err
	}
	//如果有就缓存到redis
	return user, nil
}
