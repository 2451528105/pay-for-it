package api_model

type LoginResponse struct {
	UID      string `json:"uid"`
	Nickname string `json:"nickname"`
	Sex      string `json:"sex"`
	IconURL  string `json:"icon_url"`
}
type RegisterResponse struct {
	UID      string `json:"uid"`
	Nickname string `json:"nickname"`
	Sex      string `json:"sex"`
	IconURL  string `json:"icon_url"`
}
