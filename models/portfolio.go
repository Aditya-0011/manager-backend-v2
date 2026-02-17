package models

import (
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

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
		Id               bson.ObjectID      `bson:"_id" json:"id"`
		UpdatedAt        bson.DateTime      `bson:"updatedAt" json:"updatedAt"`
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
		Name         string               `bson:"name" json:"name"`
		Description  string               `bson:"description" json:"description"`
		ImageURL     string               `bson:"imageUrl" json:"imageUrl"`
		Id           bson.ObjectID        `bson:"_id" json:"id"`
		UpdatedAt    bson.DateTime        `bson:"updatedAt" json:"updatedAt"`
		ProjectURL   *string              `bson:"projectUrl,omitempty" json:"projectUrl,omitempty"`
		GithubURL    *string              `bson:"githubUrl,omitempty" json:"githubUrl,omitempty"`
		Technologies *[]TechnologySummary `bson:"technologies,omitempty" json:"technologies,omitempty"`
		Featured     bool                 `bson:"featured" json:"featured"`
	}

	ProjectSummary struct {
		Name string        `bson:"name" json:"name"`
		Id   bson.ObjectID `bson:"_id" json:"id"`
	}

	ProjectCreateRequest struct {
		Name         string    `bson:"name" json:"name" validate:"required"`
		Description  string    `bson:"description" json:"description" validate:"required"`
		ImageURL     string    `bson:"imageUrl" json:"imageUrl" validate:"required,url"`
		ProjectURL   *string   `bson:"projectUrl,omitempty" json:"projectUrl,omitempty"`
		GithubURL    *string   `bson:"githubUrl,omitempty" json:"githubUrl,omitempty"`
		Technologies *[]string `bson:"technologies" json:"technologies,omitempty" validate:"omitempty,dive,mongodb"`
		Featured     bool      `bson:"featured" json:"featured"`
	}

	ProjectUpdateRequest struct {
		Id           string    `bson:"_id" json:"id" validate:"required,mongodb"`
		Name         string    `bson:"name" json:"name" validate:"required"`
		Description  string    `bson:"description" json:"description" validate:"required"`
		ImageURL     string    `bson:"imageUrl" json:"imageUrl" validate:"required,url"`
		ProjectURL   *string   `bson:"projectUrl,omitempty" json:"projectUrl,omitempty"`
		GithubURL    *string   `bson:"githubUrl,omitempty" json:"githubUrl,omitempty"`
		Technologies *[]string `bson:"technologies" json:"technologies,omitempty" validate:"omitempty,dive,mongodb"`
		Featured     bool      `bson:"featured" json:"featured"`
	}

	Position struct {
		Projects []ProjectSummary `bson:"projects" json:"projects"`
		Role     string           `bson:"role" json:"role"`
		Start    string           `bson:"start" json:"start"`
		End      string           `bson:"end" json:"end"`
		WorkDone string           `bson:"workDone" json:"workDone"`
	}

	PositionWrite struct {
		Role     string    `bson:"role" json:"role" validate:"required"`
		Start    string    `bson:"start" json:"start" validate:"required"`
		WorkDone string    `bson:"workDone" json:"workDone" validate:"required"`
		End      *string   `bson:"end" json:"end" validate:"omitempty"`
		Projects *[]string `bson:"projects" json:"projects,omitempty" validate:"omitempty,dive,mongodb"`
	}

	Experience struct {
		Positions    []Position          `bson:"positions" json:"positions"`
		Technologies []TechnologySummary `bson:"technologies" json:"technologies"`
		Company      string              `bson:"company" json:"company"`
		Start        string              `bson:"start" json:"start"`
		End          string              `bson:"end" json:"end"`
		Tenure       string              `bson:"tenure" json:"tenure"`
		Id           bson.ObjectID       `bson:"_id" json:"id"`
		UpdatedAt    bson.DateTime       `bson:"updatedAt" json:"updatedAt"`
	}

	ExperienceCreateRequest struct {
		Positions    []PositionWrite `bson:"positions" json:"positions" validate:"required,gt=0,dive"`
		Technologies []string        `bson:"technologies" json:"technologies" validate:"required,gt=0,dive,mongodb"`
		Company      string          `bson:"company" json:"company" validate:"required"`
	}

	ExperienceUpdateRequest struct {
		Positions    []PositionWrite `bson:"positions" json:"positions" validate:"required,gt=0,dive"`
		Technologies []string        `bson:"technologies" json:"technologies" validate:"required,gt=0,dive,mongodb"`
		Id           string          `bson:"_id" json:"id" validate:"required,mongodb"`
		Company      string          `bson:"company" json:"company" validate:"required"`
	}
)

func (r *TechnologyCreateRequest) Trim() {
	r.Name = strings.TrimSpace(r.Name)
	r.ImageURL = strings.TrimSpace(r.ImageURL)
	r.FallbackImageURL = strings.TrimSpace(r.FallbackImageURL)
}

func (r *TechnologyUpdateRequest) Trim() {
	r.Id = strings.TrimSpace(r.Id)
	r.Name = strings.TrimSpace(r.Name)
	r.ImageURL = strings.TrimSpace(r.ImageURL)
	r.FallbackImageURL = strings.TrimSpace(r.FallbackImageURL)
}

func (r *ProjectCreateRequest) Trim() {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.ImageURL = strings.TrimSpace(r.ImageURL)
	if r.ProjectURL != nil {
		trimmedProjectURL := strings.TrimSpace(*r.ProjectURL)
		r.ProjectURL = &trimmedProjectURL
	}
	if r.GithubURL != nil {
		trimmedGithubURL := strings.TrimSpace(*r.GithubURL)
		r.GithubURL = &trimmedGithubURL
	}
	if r.Technologies != nil {
		for i := range *r.Technologies {
			(*r.Technologies)[i] = strings.TrimSpace((*r.Technologies)[i])
		}
	}
}

func (r *ProjectUpdateRequest) Trim() {
	r.Id = strings.TrimSpace(r.Id)
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.ImageURL = strings.TrimSpace(r.ImageURL)
	if r.ProjectURL != nil {
		trimmedProjectURL := strings.TrimSpace(*r.ProjectURL)
		r.ProjectURL = &trimmedProjectURL
	}
	if r.GithubURL != nil {
		trimmedGithubURL := strings.TrimSpace(*r.GithubURL)
		r.GithubURL = &trimmedGithubURL
	}
	if r.Technologies != nil {
		for i := range *r.Technologies {
			(*r.Technologies)[i] = strings.TrimSpace((*r.Technologies)[i])
		}
	}
}

func (p *PositionWrite) Trim() {
	p.Role = strings.TrimSpace(p.Role)
	p.Start = strings.TrimSpace(p.Start)
	p.WorkDone = strings.TrimSpace(p.WorkDone)

	if p.End != nil {
		trimmedEnd := strings.TrimSpace(*p.End)
		p.End = &trimmedEnd
	}

	if p.Projects != nil {
		for i := range *p.Projects {
			(*p.Projects)[i] = strings.TrimSpace((*p.Projects)[i])
		}
	}
}

func (r *ExperienceCreateRequest) Trim() {
	r.Company = strings.TrimSpace(r.Company)

	for i := range r.Positions {
		r.Positions[i].Trim()
	}

	for i := range r.Technologies {
		r.Technologies[i] = strings.TrimSpace(r.Technologies[i])
	}
}

func (r *ExperienceUpdateRequest) Trim() {
	r.Id = strings.TrimSpace(r.Id)
	r.Company = strings.TrimSpace(r.Company)

	for i := range r.Positions {
		r.Positions[i].Trim()
	}

	for i := range r.Technologies {
		r.Technologies[i] = strings.TrimSpace(r.Technologies[i])
	}
}
