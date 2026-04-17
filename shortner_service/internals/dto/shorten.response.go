package dto
import(
	"github.com/gin-gonic/gin"
)

func GeneralResponse(cxt *gin.Context,err error,message string,url string,status_code int,status bool){
	cxt.JSON(status_code,gin.H{
		"message":message,
		"url": func() string{
			if err!=nil{return "";}
			return url;
		}(),
		"error":func()string{
			if(err!=nil){
				return err.Error()
			}
			return "";
		}(),
		"status":status,
	})
};