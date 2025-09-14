package add_on_service

import (
	"confluence-promotion/core-internal/core_dto"
	add_on_dto_v1 "confluence-promotion/internal/feature-add-on/dto/v1"
	add_on_entity "confluence-promotion/internal/feature-add-on/entity"
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

func (h *AddOnServiceHandler) Create(ctx context.Context, data add_on_dto_v1.AddOnRequest) (res core_dto.IDResponse, traceID string, status int, err error) {
	addOn := add_on_entity.AddOn{}
	addOn.UUID, err = uuid.NewV7()
	if err != nil {
		return res, traceID, http.StatusInternalServerError, err
	}

	err = copier.Copy(&addOn, &data)
	if err != nil {
		return res, traceID, http.StatusBadRequest, err
	}


	err = h.AddOnRepository.Create(ctx, &addOn)
	if err != nil {
		return res, traceID, http.StatusOK, err
	}
	
	return res, traceID, status, err
}