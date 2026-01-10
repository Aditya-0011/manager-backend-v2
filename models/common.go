package models

type (
	SimpleResponse struct {
		Message string `json:"message"`
	}

	DeleteRequest struct {
		Id string `json:"id" validate:"required,mongodb"`
	}
)
