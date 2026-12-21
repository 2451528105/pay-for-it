package service

import (
	"errors"
	"server/internal/api_model"
	"server/internal/model"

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
	if !CheckPassword(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid password")
	}
	return &api_model.LoginResponse{
		UID:      user.UID,
		Nickname: user.Nickname,
		Sex:      user.Sex,
		IconURL:  user.IconURL,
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
	if err != nil {
		return
	}
	err = svc.db.Create(&user).Error
	if err != nil {
		return
	}
	resp = &api_model.RegisterResponse{
		UID:      user.UID,
		Nickname: user.Nickname,
		Sex:      user.Sex,
		IconURL:  user.IconURL,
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

func CheckPassword(password, passwordHash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) == nil
}
