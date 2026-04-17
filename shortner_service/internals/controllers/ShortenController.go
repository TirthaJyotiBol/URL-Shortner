package controllers

import (
	"errors"
	"log"
	"os"
	repo "shorten_service/internals/Repo"
	"shorten_service/internals/dto"
	"shorten_service/internals/services"
	"strings"

	"github.com/joho/godotenv"
)

func validateUser(user_id string, api_token string) bool {
	api_keys, err := repo.GetApiKeys(user_id, api_token)
	if err != nil || len(api_keys) == 0 {
		return false
	}
	return true
}

// shorten a new url
func Shorten_new_url(req *dto.RequestNewShorter) (string, error) {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found: %v", err)
		return "Error in laoding env",err
	}

	userid := strings.TrimSpace(req.UserId)
	requested_url := strings.TrimSpace(req.Url)
	api_token := strings.TrimSpace(req.Api_token)

	if !validateUser(userid, api_token) {
		return "", errors.New("cannot generate new url, user not validated")
	}

	shortened_url, err := services.ShortenService(userid, api_token, requested_url)

	if err != nil {
		return "", err
	}
	shortened_base_url:= os.Getenv("BASE_SHORT_URL");
	
	return (shortened_base_url+"alias/"+shortened_url), nil
}
