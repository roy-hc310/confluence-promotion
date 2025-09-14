package add_on

import (
	add_on_controller_v1 "confluence-promotion/internal/feature-add-on/controller/v1"

	"github.com/gin-gonic/gin"
)

func Router(route *gin.RouterGroup, controller *add_on_controller_v1.AddOnController) {
	v1Route := route.Group("/v1")
	{
		v1Route.POST("/create", controller.Create)
	}
}