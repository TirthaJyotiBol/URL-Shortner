package connections

import (
	"context"
	"fmt"
	"log"

	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func connectionHelper(username string, password string, cluster string) (*mongo.Client, error) {

	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	connection_str := fmt.Sprintf("mongodb+srv://%v:%v@%v.wp3gpok.mongodb.net/?retryWrites=true&w=majority&appName=UrlShortner",
		username,
		password,
		cluster,
	)

	opts := options.Client().ApplyURI(connection_str).SetServerAPIOptions(serverAPI)

	client, err := mongo.Connect(opts)
	return client, err
}

// connect to mongo DB cluster
func ConnectMongo() *mongo.Client {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	user_name := os.Getenv("MONGO_USERNAME")
	password := os.Getenv("MONGO_PASSWORD")
	cluster := os.Getenv("MONGO_CLUSTER")

	client, err := connectionHelper(user_name, password, cluster)
	if err != nil {
		panic(err)
	}

	if err := client.Ping(context.TODO(), readpref.Primary()); err != nil {
		panic(err)
	}

	fmt.Println("MongoDB connected successfully")
	return client
}

func UrlShortnerDatabase() *mongo.Database {
	client := ConnectMongo()
	db := client.Database("url_mapings")
	return db
}
