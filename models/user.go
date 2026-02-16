package models

import (
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type (
	User struct {
		Email      string
		Password   string
		About      string
		CoverImage string
		Id         bson.ObjectID `bson:"_id"`
		UpdatedAt  bson.DateTime
	}

	UserCreate struct {
		Email      string
		Password   string
		About      string
		CoverImage string
		UpdatedAt  bson.DateTime
	}

	UserCreadentialsFromDB struct {
		Email    string        `bson:"email"`
		Password string        `bson:"password"`
		Id       bson.ObjectID `bson:"_id"`
	}

	UserBioFromDB struct {
		About      string        `bson:"about"`
		CoverImage string        `bson:"coverImage"`
		UpdatedAt  bson.DateTime `bson:"updatedAt"`
	}

	UserDetailsResponse struct {
		About      string        `json:"about"`
		CoverImage string        `json:"coverImage"`
		UpdatedAt  bson.DateTime `json:"updatedAt"`
	}

	UserEditRequest struct {
		About      string `json:"about" validate:"required"`
		CoverImage string `json:"coverImage" validate:"required,url"`
	}
)

func (r *UserEditRequest) Trim() {
	r.About = strings.TrimSpace(r.About)
	r.CoverImage = strings.TrimSpace(r.CoverImage)
}
