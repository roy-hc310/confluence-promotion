package core

import (
	"confluence-promotion/core-internal/config"
	core_persistence "confluence-promotion/core-internal/infrastructure/persistence"
	add_on_controller_v1 "confluence-promotion/internal/feature-add-on/controller/v1"
	add_on_persistence "confluence-promotion/internal/feature-add-on/persistence"
	add_on_service "confluence-promotion/internal/feature-add-on/service"
	// "confluence-promotion/core-internal/infrastructure/persistence"
)

type Initializer struct {
	AddOnControllerV1 *add_on_controller_v1.AddOnController
	AddOnService	 *add_on_service.AddOnServiceHandler
	AddOnRepository add_on_persistence.AddOnRepository
}

func NewInitializer(env core_config.Env) *Initializer {
	initializer := &Initializer{}

	postgresInfra := core_persistence.NewPostgresInfraHandler()

	initializer.AddOnRepository = add_on_persistence.NewAddOnRepositoryHandler(postgresInfra)
	initializer.AddOnService = add_on_service.NewAddOnServiceHandler(initializer.AddOnRepository)
	initializer.AddOnControllerV1 = add_on_controller_v1.NewAddOnController(initializer.AddOnService)

	return initializer
}
