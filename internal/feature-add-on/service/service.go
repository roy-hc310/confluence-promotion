package add_on_service

import add_on_persistence "confluence-promotion/internal/feature-add-on/persistence"

type AddOnServiceHandler struct {
	AddOnRepository add_on_persistence.AddOnRepository
}

func NewAddOnServiceHandler(addOnRepository add_on_persistence.AddOnRepository) *AddOnServiceHandler {
	return &AddOnServiceHandler{
		AddOnRepository: addOnRepository,
	}
}