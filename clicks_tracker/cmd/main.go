package main

import (
	"clicks_tracker/internals/kafka"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func runGinServer(port string) {
	ginEngine := gin.Default()

	ginEngine.GET("/",func(ctx *gin.Context) {
		ctx.JSON(200,gin.H{
			"status":true,
			"message":"Handler check running",
		})
	});

	if err := ginEngine.Run(port); err != nil {
		fmt.Println("Error in launching server to port  "+port+" ", err.Error())
		return
	}
	fmt.Println("Running Gin Server in PORT: ", port)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	port := os.Getenv("PORT")
	
	go func() {
		kafka.ReadClicksEvents()
	}()

	runGinServer(port)
}
