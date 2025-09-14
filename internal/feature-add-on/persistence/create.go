package add_on_persistence

import (
	add_on_entity "confluence-promotion/internal/feature-add-on/entity"
	"context"
	"fmt"
)

func (h *AddOnRepositoryHandler) Create(ctx context.Context, addOn *add_on_entity.AddOn) (err error) {

	fmt.Println("Create AddOn:", &addOn)
	h.Database.BeginTx()
	// fmt.Println("Create AddOn 2:", *addOn.Active)
	return nil
}
