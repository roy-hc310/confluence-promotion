package main

import (
	"confluence-promotion/core"
	"confluence-promotion/core-internal/config"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func main() {
	err := core_config.LoadGlobalEnv(".")
	if err != nil {
		log.Error().Msg(err.Error())
		return
	}

	g := gin.Default()

	initializer := core.NewInitializer(core_config.GlobalEnv)

	core.Router(g, initializer)

	g.Run(":" + core_config.GlobalEnv.Port)

}
