package core_entity

import (
	"time"

	"github.com/google/uuid"
)

type BaseEntity struct {
	UUID      uuid.UUID `json:"uuid"`
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
}
