package repo

import (
	"shorten_service/internals/database/connections"
	"shorten_service/internals/database/models"
)

func GetuserByID(user_id string) ([]models.User, error) {
	var users []models.User
	primaryDB, err := connections.PrimaryConnection()
	if err != nil {
		return users, err
	}

	result := primaryDB.Where("id = ?", user_id).Find(&users)
	if result.Error != nil {
		return []models.User{}, err
	}
	return users, nil
}

func GetApiKeys(user_id string, api_token string) ([]models.ApiKeys, error) {
	var keys []models.ApiKeys
	primaryDB, err := connections.PrimaryConnection()
	if err != nil {
		return keys, err
	}

	result := primaryDB.Select("api_key").Where("user_id = ?", user_id).Where("api_key = ? ", api_token).Find(&keys)
	if result.Error != nil {
		return []models.ApiKeys{}, err
	}

	return keys, nil
}
