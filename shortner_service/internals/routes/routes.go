package routes

import (
	"log"
	"shorten_service/internals/controllers"
	"shorten_service/internals/dto"
	"shorten_service/internals/helpers"

	"github.com/gin-gonic/gin"
)

func CreateRoutes(router *gin.Engine) {
	shorten_group := router.Group("/shorten")
	alias_group := router.Group("/alias")

	HealthCheck(router)
	shortenRoute(shorten_group)
	aliasesRouter(alias_group)

	// route not found
	router.NoRoute(func(ctx *gin.Context) {
		response := gin.H{"message": "Route Not Found ", "status": false}
		ctx.JSON(404, response)
	})

}

func HealthCheck(router *gin.Engine) {
	router.GET("/", func(ctx *gin.Context) {
		response := gin.H{"message": "Health check ok ", "status": true}
		ctx.JSON(200, response)
	})
}

func shortenRoute(shorten *gin.RouterGroup) {
	shorten.GET("/", func(ctx *gin.Context) {
		response := gin.H{
			"message": "Shorten ",
			"status":  true,
		}

		ctx.JSON(200, response)
	})

	shorten.POST("/", func(context *gin.Context) {
		var request dto.RequestNewShorter
		validate := helpers.ValidateRequest(context, &request)
		if validate != nil {
			dto.GeneralResponse(context, validate, "Request input is not as per format", "", 400, false)
			return
		}

		url, err := controllers.Shorten_new_url(&request)
		if err != nil {
			log.Println("Error in generating url " + err.Error())
			dto.GeneralResponse(context, err, "Url cannot be created", "", 500, false)
			return
		}

		dto.GeneralResponse(context, nil, "Url created sussessfully", url, 200, true)
	})
}

func aliasesRouter(alias_router *gin.RouterGroup) {
	// get all alias
	alias_router.GET("/", func(ctx *gin.Context) {
		controllers.GetAllAliasHandler(ctx)
	})

	alias_router.GET("/:alias", func(ctx *gin.Context) {
		controllers.HandleFetchAlias(ctx)
	})
}
