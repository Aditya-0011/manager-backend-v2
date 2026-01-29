package models

import "strings"

type (
	LoginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=8"`
	}

	Token struct {
		Id    string `json:"id"`
		Email string `json:"email"`
	}
)

func (r *LoginRequest) Trim() {
	r.Email = strings.TrimSpace(r.Email)
	r.Password = strings.TrimSpace(r.Password)
}
