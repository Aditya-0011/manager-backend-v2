package controllers

import (
	"context"
	"fmt"
	"log"
	"manager-backend/db"
	"manager-backend/models"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	layout = "2006-01"
)

var (
	technologySummaryProjection = options.Find().SetCollation(&options.Collation{
		Locale:   "en",
		Strength: 2,
	}).SetSort(
		bson.M{
			"name": 1,
		},
	).SetProjection(
		bson.M{
			"name":             1,
			"imageUrl":         1,
			"fallbackImageUrl": 1,
			"_id":              1,
		},
	)
	projectSummaryProjection = options.Find().SetCollation(&options.Collation{
		Locale:   "en",
		Strength: 2,
	}).SetProjection(
		bson.M{
			"name": 1,
			"_id":  1,
		},
	)
)

type PortfolioControllerParams struct {
	mongo *db.MongoDBParams
}

func PortfolioController(mongo *db.MongoDBParams) *PortfolioControllerParams {
	return &PortfolioControllerParams{
		mongo: mongo,
	}
}

func (cp *PortfolioControllerParams) getTechnologySummary(ctx context.Context, technologies []string) ([]models.TechnologySummary, error) {
	collection := cp.mongo.Collection(cp.mongo.TechnologyCollection)

	objectIds := make([]bson.ObjectID, len(technologies))
	for i, id := range technologies {
		_id, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return nil, err
		}
		objectIds[i] = _id
	}

	cursor, err := collection.Find(ctx, bson.M{
		"_id": bson.M{"$in": objectIds},
	}, technologySummaryProjection)

	var results []models.TechnologySummary
	err = cursor.All(ctx, &results)

	if err != nil {
		return nil, err
	}

	if len(results) != len(technologies) {
		return nil, fmt.Errorf("Invalid: One or more technologies not found")
	}

	return results, nil
}

func (cp *PortfolioControllerParams) getProjectSummaryMap(ctx context.Context, projectIDs []string) (map[string]models.ProjectSummary, error) {
	collection := cp.mongo.Collection(cp.mongo.ProjectCollection)

	uniqueIdMap := make(map[string]bson.ObjectID, len(projectIDs))
	for _, idStr := range projectIDs {
		if _, exists := uniqueIdMap[idStr]; !exists {
			id, err := bson.ObjectIDFromHex(idStr)
			if err != nil {
				return nil, err
			}
			uniqueIdMap[idStr] = id
		}
	}

	objectIds := make([]bson.ObjectID, 0, len(uniqueIdMap))
	for _, oid := range uniqueIdMap {
		objectIds = append(objectIds, oid)
	}

	cursor, err := collection.Find(ctx, bson.M{
		"_id": bson.M{"$in": objectIds},
	}, projectSummaryProjection)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []models.ProjectSummary
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	lookup := make(map[string]models.ProjectSummary, len(results))
	for _, p := range results {
		lookup[p.Id.Hex()] = p
	}

	return lookup, nil
}

func (cp *PortfolioControllerParams) createExperienceDocument(
	ctx context.Context,
	technologies []string,
	positionsReq []models.PositionWrite,
	company string,
	id *bson.ObjectID,
) (models.Experience, error) {
	if len(positionsReq) == 0 {
		return models.Experience{}, fmt.Errorf("Invalid: At least one position is required")
	}

	if id == nil {
		newId := bson.NewObjectID()
		id = &newId
	}

	technologySummary, err := cp.getTechnologySummary(ctx, technologies)
	if err != nil {
		return models.Experience{}, err
	}

	if len(technologySummary) == 0 {
		technologySummary = []models.TechnologySummary{}
	}

	sort.SliceStable(positionsReq, func(i, j int) bool {
		return positionsReq[i].Start > positionsReq[j].Start
	})

	var allProjectIDs []string
	for _, pos := range positionsReq {
		if pos.Projects == nil || len(*pos.Projects) == 0 {
			continue
		}
		allProjectIDs = append(allProjectIDs, *pos.Projects...)
	}

	projectMap, err := cp.getProjectSummaryMap(ctx, allProjectIDs)
	if err != nil {
		return models.Experience{}, err
	}

	positions := make([]models.Position, len(positionsReq))

	var earliestStart time.Time
	var latestEnd time.Time
	var finalEnd string

	for i, x := range positionsReq {
		displayPositionEnd := "Present"
		var currentPosEnd time.Time

		if x.End == nil || *x.End == "" {
			currentPosEnd = time.Now()
			displayPositionEnd = "Present"
		} else {
			parsedEnd, err := time.Parse(layout, *x.End)
			if err != nil {
				return models.Experience{}, fmt.Errorf("Invalid End Date format in position %d", i) //fiber.NewError(fiber.ErrBadRequest.Code, "Invalid End Date format in position "+fmt.Sprint(i))
			}
			currentPosEnd = parsedEnd
			displayPositionEnd = *x.End
		}

		parsedStart, err := time.Parse(layout, x.Start)
		if err != nil {
			return models.Experience{}, fmt.Errorf("Invalid Start Date format in position %d", i)
		}

		if i == len(positionsReq)-1 {
			earliestStart = parsedStart
		}

		if i == 0 {
			latestEnd = currentPosEnd
			finalEnd = displayPositionEnd
		}

		if x.Projects == nil || len(*x.Projects) == 0 {
			positions[i] = models.Position{
				Projects: []models.ProjectSummary{},
				Role:     x.Role,
				Start:    x.Start,
				End:      displayPositionEnd,
				WorkDone: x.WorkDone,
			}
			continue
		}
		projectSummaries := make([]models.ProjectSummary, len(*x.Projects))
		for j, pID := range *x.Projects {
			summary, ok := projectMap[pID]
			if !ok {
				return models.Experience{}, fmt.Errorf("Project not found: %s", pID)
			}
			projectSummaries[j] = summary
		}

		positions[i] = models.Position{
			Projects: projectSummaries,
			Role:     x.Role,
			Start:    x.Start,
			End:      displayPositionEnd,
			WorkDone: x.WorkDone,
		}

	}

	tenure := ""
	if finalEnd != "Present" {
		tenure = calculateTenure(earliestStart, latestEnd)
	}

	return models.Experience{
		Id:           *id,
		Positions:    positions,
		Technologies: technologySummary,
		Company:      company,
		Start:        positionsReq[len(positionsReq)-1].Start,
		End:          finalEnd,
		Tenure:       tenure,
		UpdatedAt:    bson.DateTime(time.Now().UnixMilli()),
	}, nil
}

func calculateTenure(start, end time.Time) string {
	years := end.Year() - start.Year()
	months := int(end.Month()) - int(start.Month())
	totalMonths := max((years*12)+months+1, 1)

	yrs := totalMonths / 12
	mos := totalMonths % 12

	tenure := ""
	if yrs > 0 {
		if mos > 0 {
			tenure = fmt.Sprintf("%d yr %d mos", yrs, mos)
		} else {
			tenure = fmt.Sprintf("%d yr", yrs)
		}
	} else {
		if totalMonths == 1 {
			tenure = "1 month"
		} else {
			tenure = fmt.Sprintf("%d mos", totalMonths)
		}
	}
	return tenure
}

func (cp *PortfolioControllerParams) Health(c fiber.Ctx) error {
	return c.SendString("Portfolio Service is healthy")
}

func (cp *PortfolioControllerParams) GetMessages(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.MessageCollection)

	var result []models.Message

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &result)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if len(result) == 0 {
		return c.JSON([]models.Message{})
	}

	return c.JSON(result)

}

func (cp *PortfolioControllerParams) DeleteMessage(c fiber.Ctx) error {
	req := c.Locals("payload").(models.DeleteRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.MessageCollection)

	result, err := collection.DeleteOne(ctx, bson.M{"_id": _id})
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if result.DeletedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Message not found")
	}

	return c.JSON(models.SimpleResponse{
		Message: "Message deleted successfully",
	})
}

func (cp *PortfolioControllerParams) GetTechnologies(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.TechnologyCollection)

	var result []models.Technology

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &result)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if len(result) == 0 {
		return c.JSON([]models.Technology{})
	}

	return c.JSON(result)
}

func (cp *PortfolioControllerParams) CreateTechnology(c fiber.Ctx) error {
	req := c.Locals("payload").(models.TechnologyCreateRequest)

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	doc := models.Technology{
		Id:               bson.NewObjectID(),
		Name:             req.Name,
		ImageURL:         req.ImageURL,
		FallbackImageURL: req.FallbackImageURL,
		Category:         req.Category,
		UpdatedAt:        bson.DateTime(time.Now().UnixMilli()),
	}

	collection := cp.mongo.Collection(cp.mongo.TechnologyCollection)

	_, err := collection.InsertOne(ctx, doc)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Technology created successfully",
	})
}

func (cp *PortfolioControllerParams) UpdateTechnology(c fiber.Ctx) error {
	req := c.Locals("payload").(models.TechnologyUpdateRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	technologyCollection := cp.mongo.Collection(cp.mongo.TechnologyCollection)
	projectCollection := cp.mongo.Collection(cp.mongo.ProjectCollection)
	experienceCollection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	updateDoc := bson.M{
		"name":             req.Name,
		"imageUrl":         req.ImageURL,
		"fallbackImageUrl": req.FallbackImageURL,
		"category":         req.Category,
		"updatedAt":        bson.DateTime(time.Now().UnixMilli()),
	}

	technologyCollectionUpdateResult, err := technologyCollection.UpdateOne(ctx, bson.M{"_id": _id}, bson.M{
		"$set": updateDoc,
	})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Technology not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	if technologyCollectionUpdateResult.ModifiedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Technology not updated")
	}

	_, err = projectCollection.UpdateMany(ctx,
		bson.M{"technologies._id": _id},
		bson.M{"$set": bson.M{
			"technologies.$.name":             req.Name,
			"technologies.$.imageUrl":         req.ImageURL,
			"technologies.$.fallbackImageUrl": req.FallbackImageURL,
		}},
	)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Technology not updated in projects")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	_, err = experienceCollection.UpdateMany(ctx,
		bson.M{"technologies._id": _id},
		bson.M{"$set": bson.M{
			"technologies.$.name":             req.Name,
			"technologies.$.imageUrl":         req.ImageURL,
			"technologies.$.fallbackImageUrl": req.FallbackImageURL,
		}},
	)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Technology not updated in experiences")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Technology updated successfully",
	})
}

func (cp *PortfolioControllerParams) DeleteTechnology(c fiber.Ctx) error {
	req := c.Locals("payload").(models.DeleteRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}
	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	technologyCollection := cp.mongo.Collection(cp.mongo.TechnologyCollection)
	projectCollection := cp.mongo.Collection(cp.mongo.ProjectCollection)
	experienceCollection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	technologyCollectionDeleteResult, err := technologyCollection.DeleteOne(ctx, bson.M{"_id": _id})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Technology not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	if technologyCollectionDeleteResult.DeletedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Technology not deleted")
	}

	_, err = projectCollection.UpdateMany(ctx,
		bson.M{"technologies._id": _id},
		bson.M{"$pull": bson.M{"technologies": bson.M{"_id": _id}}},
	)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	_, err = experienceCollection.UpdateMany(ctx,
		bson.M{"technologies._id": _id},
		bson.M{"$pull": bson.M{"technologies": bson.M{"_id": _id}}},
	)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Technology deleted successfully",
	})
}

func (cp *PortfolioControllerParams) GetProjects(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.ProjectCollection)

	var result []models.Project

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &result)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if len(result) == 0 {
		return c.JSON([]models.Project{})
	}

	return c.JSON(result)
}

func (cp *PortfolioControllerParams) CreateProject(c fiber.Ctx) error {
	req := c.Locals("payload").(models.ProjectCreateRequest)

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.ProjectCollection)

	technologySummary, err := cp.getTechnologySummary(ctx, *req.Technologies)
	if err != nil {
		if strings.Contains(err.Error(), "Invalid") {
			return fiber.NewError(fiber.ErrBadRequest.Code, strings.TrimPrefix(err.Error(), "Invalid: "))
		}
		return fiber.ErrInternalServerError
	}

	if len(technologySummary) == 0 {
		technologySummary = []models.TechnologySummary{}
	}

	doc := models.Project{
		Id:           bson.NewObjectID(),
		Technologies: &technologySummary,
		Name:         req.Name,
		Description:  req.Description,
		ImageURL:     req.ImageURL,
		ProjectURL:   req.ProjectURL,
		GithubURL:    req.GithubURL,
		Featured:     req.Featured,
		UpdatedAt:    bson.DateTime(time.Now().UnixMilli()),
	}

	_, err = collection.InsertOne(ctx, doc)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Project created successfully",
	})
}

func (cp *PortfolioControllerParams) UpdateProject(c fiber.Ctx) error {
	req := c.Locals("payload").(models.ProjectUpdateRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	projectCollection := cp.mongo.Collection(cp.mongo.ProjectCollection)
	experienceCollection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	technologySummary, err := cp.getTechnologySummary(ctx, *req.Technologies)
	if err != nil {
		if strings.Contains(err.Error(), "Invalid") {
			return fiber.NewError(fiber.ErrBadRequest.Code, strings.TrimPrefix(err.Error(), "Invalid: "))
		}
		return fiber.ErrInternalServerError
	}

	if len(technologySummary) == 0 {
		technologySummary = []models.TechnologySummary{}
	}

	updateDoc := bson.M{
		"technologies": &technologySummary,
		"name":         req.Name,
		"description":  req.Description,
		"imageUrl":     req.ImageURL,
		"projectUrl":   req.ProjectURL,
		"githubUrl":    req.GithubURL,
		"featured":     req.Featured,
		"updatedAt":    bson.DateTime(time.Now().UnixMilli()),
	}

	projectCollectionUpdateResult, err := projectCollection.UpdateOne(ctx, bson.M{"_id": _id}, bson.M{
		"$set": updateDoc,
	})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Project not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	if projectCollectionUpdateResult.ModifiedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Project not updated")
	}

	_, err = experienceCollection.UpdateMany(
		ctx,
		bson.M{"positions.projects._id": _id},
		bson.M{
			"$set": bson.M{
				"positions.$[].projects.$[project].name": req.Name,
			},
		},
		options.UpdateMany().SetArrayFilters([]any{
			bson.M{"project._id": _id},
		}),
	)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Project not updated in experiences")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Project updated successfully",
	})
}

func (cp *PortfolioControllerParams) DeleteProject(c fiber.Ctx) error {
	req := c.Locals("payload").(models.DeleteRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}
	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	projectCollection := cp.mongo.Collection(cp.mongo.ProjectCollection)
	experienceCollection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	projectCollectionDeleteResult, err := projectCollection.DeleteOne(ctx, bson.M{"_id": _id})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Project not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	if projectCollectionDeleteResult.DeletedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Project not deleted")
	}

	_, err = experienceCollection.UpdateMany(
		ctx,
		bson.M{"positions.projects._id": _id},
		bson.M{
			"$pull": bson.M{
				"positions.$[].projects": bson.M{"_id": _id},
			},
		},
	)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Project deleted successfully",
	})
}

func (cp *PortfolioControllerParams) GetExperiences(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	var result []models.Experience

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &result)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if len(result) == 0 {
		return c.JSON([]models.Experience{})
	}

	for i := range result {
		if result[i].Tenure == "" && result[i].End == "Present" {
			parsedStart, err := time.Parse(layout, result[i].Start)
			if err == nil {
				result[i].Tenure = calculateTenure(parsedStart, time.Now())
			}
		}
	}

	return c.JSON(result)
}

func (cp *PortfolioControllerParams) CreateExperience(c fiber.Ctx) error {
	req := c.Locals("payload").(models.ExperienceCreateRequest)

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	doc, err := cp.createExperienceDocument(ctx, req.Technologies, req.Positions, req.Company, nil)
	if err != nil {
		if strings.Contains(err.Error(), "Invalid") {
			return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
		}
		return fiber.ErrInternalServerError
	}

	doc.Id = bson.NewObjectID()

	_, err = collection.InsertOne(ctx, doc)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Experience created successfully",
	})
}

func (cp *PortfolioControllerParams) UpdateExperience(c fiber.Ctx) error {
	req := c.Locals("payload").(models.ExperienceUpdateRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	doc, err := cp.createExperienceDocument(ctx, req.Technologies, req.Positions, req.Company, &_id)
	if err != nil {
		if strings.Contains(err.Error(), "Invalid") {
			return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
		}
		return fiber.ErrInternalServerError
	}

	updateDoc := bson.M{
		"positions":    doc.Positions,
		"technologies": doc.Technologies,
		"company":      doc.Company,
		"start":        doc.Start,
		"end":          doc.End,
		"tenure":       doc.Tenure,
		"updatedAt":    doc.UpdatedAt,
	}

	result, err := collection.UpdateOne(ctx, bson.M{"_id": _id}, bson.M{
		"$set": updateDoc,
	})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Experience not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	if result.ModifiedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Experience not updated")
	}

	return c.JSON(models.SimpleResponse{
		Message: "Experience updated successfully",
	})

}

func (cp *PortfolioControllerParams) DeleteExperience(c fiber.Ctx) error {
	req := c.Locals("payload").(models.DeleteRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}
	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.ExperienceCollection)

	result, err := collection.DeleteOne(ctx, bson.M{"_id": _id})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Experience not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	if result.DeletedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Experience not deleted")
	}

	return c.JSON(models.SimpleResponse{
		Message: "Experience deleted successfully",
	})
}
