package add_on_persistence

import (
	core_persistence "confluence-promotion/core-internal/infrastructure/persistence"
	add_on_entity "confluence-promotion/internal/feature-add-on/entity"
	"context"

)

type AddOnRepository interface {
	Create(ctx context.Context, addOn *add_on_entity.AddOn) (err error)
}

type AddOnRepositoryHandler struct {
	Database core_persistence.DatabaseInfra
}

func NewAddOnRepositoryHandler(database core_persistence.DatabaseInfra) *AddOnRepositoryHandler {
	return &AddOnRepositoryHandler{
		Database: database,
	}
}