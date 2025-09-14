package add_on_controller_v1

import (
	"confluence-promotion/core-internal/core_dto"
	add_on_dto_v1 "confluence-promotion/internal/feature-add-on/dto/v1"
	add_on_service "confluence-promotion/internal/feature-add-on/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AddOnController struct {
	AddOnService *add_on_service.AddOnServiceHandler
}

func NewAddOnController(addOnService *add_on_service.AddOnServiceHandler) *AddOnController {
	return &AddOnController{
		AddOnService: addOnService,
	}
}

func (c *AddOnController) Create(g *gin.Context) {
	// Implement the logic to handle the create request
	res := core_dto.BaseResponse{}

	body := add_on_dto_v1.AddOnRequest{}
	err := g.ShouldBindJSON(&body)
	if err != nil {
		res.Errors = append(res.Errors, err.Error())
		g.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	data, traceID, statusCode, err := c.AddOnService.Create(g.Request.Context(), body)
	if err != nil {
		res.Errors = append(res.Errors, err.Error())
		g.AbortWithStatusJSON(statusCode, res)
		return
	}

	res.Data = data
	res.TraceID = traceID
	res.Succeeded = true
	g.JSON(statusCode, res)
}
