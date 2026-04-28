package db

import (
	"context"
	"fmt"
	"log"
	"manager-backend/models"
	"time"

	"github.com/bytedance/sonic"
	fiberRedisStorage "github.com/gofiber/storage/redis/v3"
	"github.com/google/uuid"
	driver "github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

const (
	sessionDuration = 15 * time.Minute
	timeoutDuration = 10 * time.Second
)

var (
	createSessionScript = driver.NewScript(`
		local mapping_key = KEYS[1]
		local new_session_key = KEYS[2]
		local new_session_data = ARGV[1]
		local duration = ARGV[2]

		local old_session_key = redis.call("GET", mapping_key)
		if old_session_key then
			redis.call("DEL", old_session_key)
		end

		redis.call("SET", mapping_key, new_session_key, "EX", duration)
		redis.call("SET", new_session_key, new_session_data, "EX", duration)

		return "OK"
	`)

	deleteSessionScript = driver.NewScript(`
		local mapping_key = KEYS[1]
		local session_id = ARGV[1]
		
		redis.call("DEL", session_id)
		
		if redis.call("GET", mapping_key) == session_id then
			redis.call("DEL", mapping_key)
		end
		
		return 1
	`)
)

type RedisParams struct {
	client          *driver.Client
	SessionDuration time.Duration
	Store           *fiberRedisStorage.Storage
}

func ConnectRedis(uri string) (*RedisParams, error) {
	opt, err := driver.ParseURL(uri)

	if err != nil {
		return nil, err
	}

	opt.PoolSize = 50
	opt.MinIdleConns = 10
	opt.MaxIdleConns = 25
	opt.ConnMaxIdleTime = 30 * time.Second
	opt.ConnMaxLifetime = 5 * time.Minute
	opt.PoolTimeout = 4 * time.Second
	opt.DialTimeout = 5 * time.Second
	opt.ReadTimeout = 3 * time.Second
	opt.WriteTimeout = 3 * time.Second
	opt.MaintNotificationsConfig = &maintnotifications.Config{
		Mode: maintnotifications.ModeDisabled,
	}

	client := driver.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), timeoutDuration)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Println("Connected to Redis!")

	store := fiberRedisStorage.NewFromConnection(client)

	return &RedisParams{
		client:          client,
		SessionDuration: sessionDuration,
		Store:           store,
	}, nil
}

func (r *RedisParams) CreateSession(ctx context.Context, userId, userEmail string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeoutDuration)
	defer cancel()

	mappingKey := fmt.Sprintf("active:%s", userEmail)

	sessionId, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	sessionKey := sessionId.String()

	tokenData := models.Token{
		Id:    userId,
		Email: userEmail,
	}
	jsonData, err := sonic.Marshal(tokenData)
	if err != nil {
		return "", err
	}

	err = createSessionScript.Run(ctx, r.client,
		[]string{mappingKey, sessionKey},
		jsonData, int(sessionDuration.Seconds()),
	).Err()

	return sessionKey, err
}

func (r *RedisParams) GetSession(ctx context.Context, key string) (models.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, timeoutDuration)
	defer cancel()

	val, err := r.client.Get(ctx, key).Result()

	if err == driver.Nil {
		return models.Token{}, fmt.Errorf("invalid session")
	}
	if err != nil {
		return models.Token{}, err
	}

	var tokenData models.Token
	if err := sonic.Unmarshal([]byte(val), &tokenData); err != nil {
		return models.Token{}, err
	}
	return tokenData, nil
}

func (r *RedisParams) ExtendSession(sessionId, mappingKey string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeoutDuration)
	defer cancel()

	pipe := r.client.Pipeline()
	pipe.Expire(ctx, sessionId, sessionDuration)
	pipe.Expire(ctx, mappingKey, sessionDuration)
	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisParams) DeleteSession(sessionId, mappingKey string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeoutDuration)
	defer cancel()

	return deleteSessionScript.Run(ctx, r.client, []string{mappingKey}, sessionId).Err()
}

func (r *RedisParams) Close() error {
	log.Println("Disconnecting from Redis...")
	if r.Store != nil {
		log.Println("Closing Redis store...")
		return r.Store.Close()
	}
	return r.client.Close()
}
