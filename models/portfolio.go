package models

import "go.mongodb.org/mongo-driver/v2/bson"

type (
	Message struct {
		Id       bson.ObjectID `bson:"_id" json:"id"`
		Name     string        `bson:"name" json:"name"`
		Email    string        `bson:"email" json:"email"`
		Messages []string      `bson:"messages" json:"messages"`
	}

	MessagesDeleteRequest struct {
		Id string `json:"id" validate:"required;mongodb"`
	}
)
