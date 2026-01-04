package models

import "go.mongodb.org/mongo-driver/v2/bson"

type (
	User struct {
		Id         bson.ObjectID
		Email      string
		Password   string
		About      string
		CoverImage string
	}

	UserCreate struct {
		Email      string
		Password   string
		About      string
		CoverImage string
	}

	UserCreadentialsFromDB struct {
		Id       bson.ObjectID `bson:"_id"`
		Email    string        `bson:"email"`
		Password string        `bson:"password"`
	}

	UserBioFromDB struct {
		About      string `bson:"about"`
		CoverImage string `bson:"coverImage"`
	}

	UserDetailsResponse struct {
		About      string `json:"about"`
		CoverImage string `json:"coverImage"`
	}

	UserEditRequest struct {
		About      string `json:"about" validate:"required"`
		CoverImage string `json:"coverImage" validate:"required,url"`
	}

	UserEditResponse struct {
		Message string `json:"message"`
	}
)
