package db

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	messagesCollection = "messages"
	usersCollection    = "users"
)

type MongoDBParams struct {
	client             *mongo.Client
	database           *mongo.Database
	MessagesCollection string
	UsersCollection    string
}

func ConnectMongoDB(uri, databaseName string) (*MongoDBParams, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	log.Println("Connected to MongoDB!")

	return &MongoDBParams{
		client:   client,
		database: client.Database(databaseName),
		MessagesCollection: messagesCollection,
		UsersCollection:    usersCollection,
	}, nil
}

func (m *MongoDBParams) Collection(name string) *mongo.Collection {
	return m.database.Collection(name)
}

func (m *MongoDBParams) Disconnect() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}
