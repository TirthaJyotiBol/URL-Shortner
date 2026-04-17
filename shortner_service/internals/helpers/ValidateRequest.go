package helpers

import (
	"github.com/gin-gonic/gin"
)

func ValidateRequest(context *gin.Context,request any) error {
	if err := context.ShouldBindJSON(request); err != nil {
		return err
	}
	return nil
}
