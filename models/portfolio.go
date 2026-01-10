package models

import "go.mongodb.org/mongo-driver/v2/bson"

type TechnologyCategory int8

const (
	Invalid TechnologyCategory = iota
	Frontend
	Backend
	Db
	Language
	Tool
	Academics
	None
)

type (
	Message struct {
		Messages []string      `bson:"messages" json:"messages"`
		Name     string        `bson:"name" json:"name"`
		Email    string        `bson:"email" json:"email"`
		Id       bson.ObjectID `bson:"_id" json:"id"`
	}

	Technology struct {
		Name             string             `bson:"name" json:"name"`
		ImageURL         string             `bson:"imageUrl" json:"imageUrl"`
		FallbackImageURL string             `bson:"fallbackImageUrl" json:"fallbackImageUrl"`
		UpdatedAt        bson.DateTime      `bson:"updatedAt" json:"updatedAt"`
		Id               bson.ObjectID      `bson:"_id" json:"id"`
		Category         TechnologyCategory `bson:"category" json:"category"`
	}

	TechnologySummary struct {
		Name             string        `bson:"name" json:"name"`
		ImageURL         string        `bson:"imageUrl" json:"imageUrl"`
		FallbackImageURL string        `bson:"fallbackImageUrl" json:"fallbackImageUrl"`
		Id               bson.ObjectID `bson:"_id" json:"id"`
	}

	TechnologyCreateRequest struct {
		Name             string             `bson:"name" json:"name" validate:"required"`
		ImageURL         string             `bson:"imageUrl" json:"imageUrl" validate:"required,url"`
		FallbackImageURL string             `bson:"fallbackImageUrl" json:"fallbackImageUrl" validate:"required,url"`
		Category         TechnologyCategory `bson:"category" json:"category" validate:"required,oneof=1 2 3 4 5 6 7"`
	}

	TechnologyUpdateRequest struct {
		Id               string             `bson:"_id" json:"id" validate:"required,mongodb"`
		Name             string             `bson:"name" json:"name" validate:"required"`
		ImageURL         string             `bson:"imageUrl" json:"imageUrl" validate:"required,url"`
		FallbackImageURL string             `bson:"fallbackImageUrl" json:"fallbackImageUrl" validate:"required,url"`
		Category         TechnologyCategory `bson:"category" json:"category" validate:"required,oneof=1 2 3 4 5 6 7"`
	}

	Project struct {
		Technologies []TechnologySummary `bson:"technologies" json:"technologies"`
		Name         string              `bson:"name" json:"name"`
		Description  string              `bson:"description" json:"description"`
		ImageURL     string              `bson:"imageUrl" json:"imageUrl"`
		ProjectURL   string              `bson:"projectUrl" json:"projectUrl"`
		UpdatedAt    bson.DateTime       `bson:"updatedAt" json:"updatedAt"`
		Id           bson.ObjectID       `bson:"_id" json:"id"`
	}

	ProjectSummary struct {
		Name string        `bson:"name" json:"name"`
		Id   bson.ObjectID `bson:"_id" json:"id"`
	}

	ProjectCreateRequest struct {
		Technologies []string `bson:"technologies" json:"technologies" validate:"required,gt=0,dive,mongodb"`
		Name         string   `bson:"name" json:"name" validate:"required"`
		Description  string   `bson:"description" json:"description" validate:"required"`
		ImageURL     string   `bson:"imageUrl" json:"imageUrl" validate:"required,url"`
		ProjectURL   string   `bson:"projectUrl" json:"projectUrl" validate:"required,url"`
	}

	ProjectUpdateRequest struct {
		Technologies []string `bson:"technologies" json:"technologies" validate:"required,gt=0,dive,mongodb"`
		Id           string   `bson:"_id" json:"id" validate:"required,mongodb"`
		Name         string   `bson:"name" json:"name" validate:"required"`
		Description  string   `bson:"description" json:"description" validate:"required"`
		ImageURL     string   `bson:"imageUrl" json:"imageUrl" validate:"required,url"`
		ProjectURL   string   `bson:"projectUrl" json:"projectUrl" validate:"required,url"`
	}

	position struct {
		Projects []ProjectSummary `bson:"projects" json:"projects"`
		Role     string           `bson:"role" json:"role"`
		Tenure   string           `bson:"tenure" json:"tenure"`
		WorkDone string           `bson:"workDone" json:"workDone"`
	}

	positionWrite struct {
		Projects []string `bson:"projects" json:"projects" validate:"required,dive,mongodb"`
		Role     string   `bson:"role" json:"role" validate:"required"`
		Tenure   string   `bson:"tenure" json:"tenure" validate:"required"`
		WorkDone string   `bson:"workDone" json:"workDone" validate:"required"`
	}

	Experience struct {
		Positions    []position          `bson:"positions" json:"positions"`
		Technologies []TechnologySummary `bson:"technologies" json:"technologies"`
		Company      string              `bson:"company" json:"company"`
		Tenure       string              `bson:"tenure" json:"tenure"`
		UpdatedAt    bson.DateTime       `bson:"updatedAt" json:"updatedAt"`
		Id           bson.ObjectID       `bson:"_id" json:"id"`
	}

	ExperienceCreateRequest struct {
		Positions    []positionWrite `bson:"positions" json:"positions" validate:"required,gt=0,dive"`
		Technologies []string        `bson:"technologies" json:"technologies" validate:"required,gt=0,dive,mongodb"`
		Company      string          `bson:"company" json:"company" validate:"required"`
	}

	ExperienceUpdateRequest struct {
		Positions    []positionWrite `bson:"positions" json:"positions" validate:"required,gt=0,dive"`
		Technologies []string        `bson:"technologies" json:"technologies" validate:"required,gt=0,dive,mongodb"`
		Id           string          `bson:"_id" json:"id" validate:"required,mongodb"`
		Company      string          `bson:"company" json:"company" validate:"required"`
	}
)
