package service

import (
	"errors"
	"server/internal/api_model"
	"server/internal/model"
	"server/pkg/tools"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Login(req api_model.LoginRequest) (resp *api_model.LoginResponse, err error) {
	var user model.User
	err = svc.db.Where("uid=?", req.UID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("invalid uid")
	}
	if err != nil {
		return nil, err
	}
	if !checkPassword(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid password")
	}
	user.Token, user.TokenExpire = newToken(user.UID)
	err = svc.db.Save(&user).Error
	if err != nil {
		return nil, err
	}
	return &api_model.LoginResponse{
		UID:         user.UID,
		Token:       user.Token,
		TokenExpire: user.TokenExpire,
	}, nil
}
func Register(req api_model.RegisterRequest) (resp *api_model.RegisterResponse, err error) {
	if req.UID == "" || req.Password == "" {
		return nil, errors.New("uid or password empty")
	}
	var user model.User
	err = svc.db.Where("uid=?", req.UID).First(&user).Error

	if err == nil {
		return nil, errors.New("repeated uid")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	user = model.User{
		UID:      req.UID,
		Sex:      req.Sex,
		Nickname: req.Nickname,
		Email:    req.Email,
		IconURL:  req.IconURL,
	}
	user.PasswordHash, err = hashPassword(req.Password)
	user.Token, user.TokenExpire = newToken(user.UID)
	if err != nil {
		return
	}
	err = svc.db.Create(&user).Error
	if err != nil {
		return
	}
	resp = &api_model.RegisterResponse{
		UID:         user.UID,
		Token:       user.Token,
		TokenExpire: user.TokenExpire,
	}
	return
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func checkPassword(password, passwordHash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) == nil
}

func newToken(uid string) (token string, TokenExpire int64) {
	cur := time.Now()
	token = uid + "_" + strconv.FormatInt(cur.UnixMilli(), 10) + "_" + tools.RandStr(32)
	TokenExpire = cur.Add(8 * time.Hour).Unix()
	return
}

func CheckToken(uid, token string) (err error) {
	if uid == "" {
		return errors.New("非法ws连接，缺少uid")
	}
	var user model.User
	err = svc.db.Where("uid=?", uid).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("invalid uid")
	}
	if err != nil {
		return err
	}
	if user.Token != token || user.TokenExpire <= time.Now().Unix() {
		return errors.New("invalid token")
	}
	return nil
}
