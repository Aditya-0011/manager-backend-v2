package models

import "strings"

type (
	SimpleResponse struct {
		Message string `json:"message"`
	}

	DeleteRequest struct {
		Id string `json:"id" validate:"required,mongodb"`
	}
)

func (r *DeleteRequest) Trim() {
	r.Id = strings.TrimSpace(r.Id)
}
