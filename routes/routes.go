package routes

import (
	"blog-api/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {

	r.POST("/blogs", controllers.CreateBlog)

}
