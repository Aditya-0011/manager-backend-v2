package models

type (
	LoginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=8"`
	}

	LoginResponse struct {
		Message string `json:"message"`
	}

	LogoutResponse struct {
		Message string `json:"message"`
	}

	Token struct {
		Id    string `json:"id"`
		Email string `json:"email"`
	}
)
