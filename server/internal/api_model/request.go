package api_model

type LoginRequest struct {
	UID      string `json:"uid"`
	Password string `json:"password"`
}
type RegisterRequest struct {
	UID      string `json:"uid"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Sex      string `json:"sex"`
	IconURL  string `json:"icon_url"`
}
