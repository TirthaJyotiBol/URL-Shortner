package services

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type BucketDetails struct {
	BucketLimit int16
	RedisConn   *redis.ClusterClient
	RedisKey    string
}

// Validate bucket details
func validateBucketDetails(details *BucketDetails) bool {
	if details == nil {
		return false
	}

	if details.BucketLimit == 0 || len(details.RedisKey) == 0 || details.RedisConn == nil {
		return false
	}

	return true
}

func LimitRate(details *BucketDetails) bool {
	if !validateBucketDetails(details) {
		fmt.Println("Not validated")
		return false
	}

	ctx := context.Background()

	// Set key to 0 with TTL 1s if it doesn't exist
	_, err := details.RedisConn.re(ctx, details.RedisKey, 0, time.Second).Result()
	if err != nil {
		fmt.Println("Error setting key:", err)
		return false
	}

	// Increment the counter and get the new value
	currValueInt, err := details.RedisConn.IncrBy(ctx, details.RedisKey, 1).Result()
	if err != nil {
		fmt.Println("Error incrementing key:", err)
		return false
	}

	// Compare with bucket limit
	if currValueInt > int64(details.BucketLimit) {
		return false
	}

	return true
}
