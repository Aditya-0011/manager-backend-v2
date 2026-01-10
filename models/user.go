package models

import "go.mongodb.org/mongo-driver/v2/bson"

type (
	User struct {
		Id         bson.ObjectID `bson:"_id"`
		Email      string
		Password   string
		About      string
		CoverImage string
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
		Id       bson.ObjectID `bson:"_id"`
		Email    string        `bson:"email"`
		Password string        `bson:"password"`
	}

	UserBioFromDB struct {
		About      string        `bson:"about"`
		CoverImage string        `bson:"coverImage"`
		UpdatedAt  bson.DateTime `bson:"updatedAt"`
	}

	UserDetailsResponse struct {
		About      string `json:"about"`
		CoverImage string `json:"coverImage"`
		UpdatedAt  int64  `json:"updatedAt"`
	}

	UserEditRequest struct {
		About      string `json:"about" validate:"required"`
		CoverImage string `json:"coverImage" validate:"required,url"`
	}
)
