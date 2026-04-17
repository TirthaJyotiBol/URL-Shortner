package services

// works for redirection of url

import (
	"context"
	"errors"
	"log"
	repo "shorten_service/internals/Repo"
	"shorten_service/internals/database/connections"

	"github.com/redis/go-redis/v9"
)

func AliasRedirection(alias string) (string, error) {

	urlRedis, errRedis := doesExistsInRedis(alias)

	if errRedis != nil {
		return "", errRedis
	}

	// if found in redis - return from redis
	if len(urlRedis) != 0 {
		log.Println("Url found in redis.....",urlRedis)
		return urlRedis, nil
	}

	log.Println("Fetching from mongoDB....")
	urlDB, errDB := searchAliasInDB(alias)
	if errDB != nil {
		log.Println("Error in fetching from mongo DB...", errDB.Error())
		return "", errDB
	}
	if len(urlDB) == 0 {
		log.Println("Url length is 0 from mongoDB")
		return "", errors.New("url of length 0 found in database")
	}

	log.Println("inserting in redis")
	// upto now data is found in database, store this data in redis
	err := insertToRedisCluster(alias, urlDB)
	if err != nil {
		log.Println("Error in insertion in redis,", err.Error())
	}

	return urlDB, nil
}

// insert to general connection cluster
func insertToRedisCluster(key string, value string) error {	
	client, err := connections.RedisGeneralConnection()
	if err != nil {
		return err
	}

	insertDataError := client.Set(context.Background(), key, value, 0).Err()
	if insertDataError != nil {
		return err
	}
	return nil
}

func searchAliasInDB(alias string) (string, error) {
	url, err := repo.GetAliasByName(alias)
	return url, err
}

func doesExistsInRedis(alias string) (string, error) {
	client, err := connections.RedisGeneralConnection()
	if err != nil {
		return "", err
	}

	redisData, err := client.Get(context.Background(), alias).Result()
	if err != nil {
		if err == redis.Nil {
			log.Println("Data doesnot exists in redis ", err.Error())
			return "", nil
		}

		log.Println("Error in getting from redis....", err.Error())
		return "", err
	}
	return redisData, nil
}
