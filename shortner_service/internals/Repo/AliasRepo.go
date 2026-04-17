package repo

import (
	"context"
	"fmt"
	db_conn "shorten_service/internals/database/connections"
	"shorten_service/internals/database/models"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// get all alias
func DoesAliasExists(alias string) (bool, error) {
	mongo_db := db_conn.UrlShortnerDatabase()
	collection := mongo_db.Collection("alias_mapping")
	filter := bson.M{"alias": alias}
	var result map[string]any

	err := collection.FindOne(context.TODO(), filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func GetAliasByName(alias string) (string, error) {

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongo_db := db_conn.UrlShortnerDatabase()
	collection := mongo_db.Collection("alias_mapping")
	filters := bson.M{"alias": alias}

	var res models.AliasMapping

	err := collection.FindOne(ctx, filters).Decode(&res)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", fmt.Errorf("alias not found: %s", alias)
		}
		return "", err
	}

	// Return the ORIGINAL URL, not the alias
	return res.LongURL, nil
}

// creates new aliases
func StoreNewAlias(newAlias models.Alias) error {
	DB, err := db_conn.PrimaryConnection()
	if err != nil {
		return err
	}
	result := DB.Create(&newAlias)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func InsertAliasMongo(newAlias models.AliasMapping) error {
	db := db_conn.UrlShortnerDatabase()

	collection := db.Collection("alias_mapping")
	_, err := collection.InsertOne(context.TODO(), newAlias)
	return err
}

func GetAllAlias() ([]models.AliasMapping, error) {
	db := db_conn.UrlShortnerDatabase()
	collection := db.Collection("alias_mapping")
	var aliases []models.AliasMapping

	filter := bson.M{}
	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find documents: %w", err)
	}
	defer cursor.Close(context.TODO())

	if err := cursor.All(context.TODO(), &aliases); err != nil {
		return nil, fmt.Errorf("failed to decode documents: %w", err)
	}

	return aliases, nil
}
