package core

import (
	// template "confluence-promotion/internal/feature-template"

	add_on "confluence-promotion/internal/feature-add-on"

	"github.com/gin-gonic/gin"
)

func Router(g *gin.Engine, initializer *Initializer) {

	route := g.Group("/api")

	addOnRouter := route.Group("/add-on")
	add_on.Router(addOnRouter, initializer.AddOnControllerV1)
}
