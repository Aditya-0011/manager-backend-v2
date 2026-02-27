package db

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	messageCollection    = "message"
	userCollection       = "user"
	technologyCollection = "technology"
	projectCollection    = "project"
	experienceCollection = "experience"
)

type MongoDBParams struct {
	client               *mongo.Client
	database             *mongo.Database
	MessageCollection    string
	UserCollection       string
	TechnologyCollection string
	ProjectCollection    string
	ExperienceCollection string
}

func ConnectMongoDB(uri, databaseName string) (*MongoDBParams, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	configs := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(50).
		SetMinPoolSize(10).
		SetMaxConnecting(5).
		SetMaxConnIdleTime(30 * time.Second).
		SetServerSelectionTimeout(5 * time.Second).
		SetConnectTimeout(10 * time.Second)

	client, err := mongo.Connect(configs)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	log.Println("Connected to MongoDB!")

	return &MongoDBParams{
		client:               client,
		database:             client.Database(databaseName),
		MessageCollection:    messageCollection,
		UserCollection:       userCollection,
		TechnologyCollection: technologyCollection,
		ProjectCollection:    projectCollection,
		ExperienceCollection: experienceCollection,
	}, nil
}

func (m *MongoDBParams) Collection(name string) *mongo.Collection {
	return m.database.Collection(name)
}

func (m *MongoDBParams) Disconnect() error {
	log.Println("Disconnecting from MongoDB...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}
