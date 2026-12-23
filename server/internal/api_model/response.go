package api_model

type LoginResponse struct {
	UID         string `json:"uid"`
	Token       string `json:"token"`
	TokenExpire int64  `json:"token_expire"`
}
type RegisterResponse struct {
	UID         string `json:"uid"`
	Token       string `json:"token"`
	TokenExpire int64  `json:"token_expire"`
}
