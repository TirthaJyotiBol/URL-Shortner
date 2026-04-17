package connections;

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
);


func createRedisConnection(nodes []string) (*redis.ClusterClient,error){
	ctx := context.Background()
	rdb := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: nodes,
		RouteByLatency: true,
		RouteRandomly:  true,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("Failed to connect to cluster:", err)
		return nil,err;
	}
	fmt.Println("Connected to Redis Cluster!")
	return rdb,nil;
}

func RedisGeneralConnection() (*redis.ClusterClient, error) {
	nodes := []string{
		"127.0.0.1:7000",
		"127.0.0.1:7001", 
		"127.0.0.1:7002",
		"127.0.0.1:7003",
		"127.0.0.1:7004",
		"127.0.0.1:7005",
	}
	return createRedisConnection(nodes) 
}