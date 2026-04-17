package controllers

import (
	"log"
	repo "shorten_service/internals/Repo"
	"shorten_service/internals/kafka"
	"shorten_service/internals/services"
	"time"

	"github.com/gin-gonic/gin"
)

func HandleFetchAlias(context *gin.Context) {
	alias := context.Param("alias")

	if len(alias) == 0 {
		response := gin.H{"message": "Please pass a valid alias in the url", "status": false}
		context.JSON(404, response)
		return
	}

	// url, err := repo.GetAliasByName(alias)
	url, err := services.AliasRedirection(alias)

	if err != nil {
		log.Println("Error in getting alias name ", err.Error())
		response := gin.H{"message": "Error in getting data, please try again after sometime", "status": false, "error": err.Error()}
		context.JSON(404, response)
		return
	}

	// create an event and send it to kafka, in the other server it need to fetch the data and check and update
	event := kafka.ClicksEvent{
		Alias:    alias,
		Browser:  context.GetHeader("User-Agent"),
		Device:   "Adroid", // will change later
		DateTime: time.Now().Format(time.RFC3339),
	}

	kafka.SendClicksEvent(event)

	// redirect the alias to new url
	context.Redirect(303, url)
}

func GetAllAliasHandler(context *gin.Context) {
	aliases, err := repo.GetAllAlias()
	if err != nil {
		response := gin.H{
			"message": "Failed to fetch aliases",
			"status":  false,
			"error":   err.Error(),
		}
		context.JSON(500, response)
		return
	}

	response := gin.H{
		"message": "Aliases fetched successfully",
		"status":  true,
		"aliases": aliases,
		"count":   len(aliases),
	}
	context.JSON(200, response)
}
