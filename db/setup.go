package db

import (
	"log"
	"os"
)

type DatabaseParams struct {
	Mongo *MongoDBParams
	Redis *RedisParams
}

func Setup() (*DatabaseParams, error) {
	mongoURI := os.Getenv("MONGO_URL")
	if mongoURI == "" {
		log.Fatal("MONGO_URL environment variable is not set")
	}

	mongoDb := os.Getenv("MONGO_DB")
	if mongoDb == "" {
		log.Fatal("MONGO_DB environment variable is not set")
	}

	mongo, err := ConnectMongoDB(mongoURI, mongoDb)
	if err != nil {
		return nil, err
	}

	log.Println("MongoDB initialized")

	redisURI := os.Getenv("REDIS_URL")
	if redisURI == "" {
		log.Fatal("REDIS_URL environment variable is not set")
	}

	redis, err := ConnectRedis(redisURI)
	if err != nil {
		mongo.Disconnect()
		return nil, err
	}

	log.Println("Redis initialized")

	return &DatabaseParams{
		Mongo: mongo,
		Redis: redis,
	}, nil
}

func (s *DatabaseParams) Cleanup() error {
	log.Println("Closing database connections")
	if err := s.Mongo.Disconnect(); err != nil {
		log.Printf("Error disconnecting MongoDB: %v", err)
	}

	if err := s.Redis.Close(); err != nil {
		log.Printf("Error closing Redis: %v", err)
	}

	return nil
}
