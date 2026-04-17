package main

import (
	"fmt"
	"log"

	"shorten_service/internals/database/connections"
	"shorten_service/internals/routes"
	"shorten_service/internals/services"

	"github.com/gin-gonic/gin"
)

func limit() bool {
	redis_conn, err := connections.RedisGeneralConnection()
	if err != nil {
		fmt.Println("Error in redis Connection ", err)
		return false
	}

	bucket_details := services.BucketDetails{
		BucketLimit: 1,
		RedisKey:    "rate_limit_test_key",
		RedisConn:   redis_conn,
	}

	return services.LimitRate(&bucket_details)
}

func RateLimitMiddleware() gin.HandlerFunc {
	fmt.Println("Inside middleware")
	return func(c *gin.Context) {
		if !limit() {
			c.JSON(429, gin.H{
				"error": "Rate limit exceeded",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func main() {
	r := gin.Default()

	r.Use(RateLimitMiddleware())

	routes.CreateRoutes(r)
	fmt.Println("Go Server running in port 8080")

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
