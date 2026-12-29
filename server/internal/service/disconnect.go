package service

import "time"

func Disconnect(uid string) {
	user, err := getUserFromHot(uid)
	if err != nil {
		return
	}
	user.Online = false
	user.LastOnlineTime = time.Now().UnixMilli()
	if err = saveUserToHot(user); err != nil {
		return
	}
}
