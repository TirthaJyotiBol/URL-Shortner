// short url service helps in generating short url for users and stores in table if it doesnot exists
package services

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	repo "shorten_service/internals/Repo"
	"shorten_service/internals/database/models"
	"time"

	"math/big"
)

const base63Charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz_"

func generateAlias(length int) (string, error) {
	result := make([]byte, length)
	base := big.NewInt(int64(len(base63Charset)))

	for i := range length {
		num, err := rand.Int(rand.Reader, base)
		if err != nil {
			return "", err
		}
		result[i] = base63Charset[num.Int64()]
	}
	return string(result), nil
}

func StoreNewAlias(url string, alias string, user_id string) error {
	newAlias := models.Alias{
		Url:    url,
		UserId: user_id,
		Alias:  alias,
		Status: 1,
	}
	err := repo.StoreNewAlias(newAlias)
	if err != nil {
		return err
	}
	return nil
}

func StoreNewAliasMongo(shortCode string, longUrl string, userid string) error {
	newAlias := models.AliasMapping{
		Alias:     shortCode,
		LongURL:   longUrl,
		CreatedAt: time.Now(),
		Status:    1,
		UserId:    userid,
	}

	err := repo.InsertAliasMongo(newAlias)

	if err != nil {
		return err
	}

	return nil
}

// generates a new alias, checks in db if alias exists if exists then
func ShortenService(userid string, apitoken string, url string) (string, error) {
	const maxRetries = 5

	for range maxRetries {
		alias, err := generateAlias(7)
		if err != nil {
			return "", err
		}
		does_alias_exists, err := repo.DoesAliasExists(alias)
		fmt.Println(does_alias_exists)

		if err != nil {
			return "", err
		}

		//  alias doesnot exists
		if !does_alias_exists {
			// err := StoreNewAlias(url, alias, userid)
			err := StoreNewAliasMongo(alias, url, userid)
			if err == nil {
				return alias, nil
			} else {
				log.Println("Error in conn: ", err)
			}
		}

	}

	return "", errors.New("alias cannot be created at the moment")
}
