package dto

type RequestNewShorter struct {
	Api_token string `json:"api_token" binding:"required"`
	Url       string `json:"url" binding:"required"`
	UserId    string `json:"user_id" binding:"required"`
}
