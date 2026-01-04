package db

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"manager-backend/models"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	SessionDuration = 15 * time.Minute
)

type RedisParams struct {
	client *redis.Client
}

func ConnectRedis(uri string) (*RedisParams, error) {
	opt, err := redis.ParseURL(uri)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Println("Connected to Redis!")

	return &RedisParams{
		client: client,
	}, nil
}

func (r *RedisParams) CreateSession(ctx context.Context, userId, userEmail string) (string, error) {
	mappingKey := fmt.Sprintf("active:%s", userEmail)

	oldSession, err := r.client.Get(ctx, mappingKey).Result()
	if err == nil && oldSession != "" {
		r.client.Del(ctx, oldSession)
	}

	sessionId, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	sessionKey := sessionId.String()

	tokenData := models.Token{
		Id:    userId,
		Email: userEmail,
	}
	jsonData, err := json.Marshal(tokenData)
	if err != nil {
		return "", err
	}

	script := `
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
    `

	err = r.client.Eval(ctx, script,
		[]string{mappingKey, sessionKey},
		jsonData, int(SessionDuration.Seconds()),
	).Err()

	return sessionKey, err
}

func (r *RedisParams) GetSession(ctx context.Context, key string) (models.Token, error) {
	val, err := r.client.Get(ctx, key).Result()

	if err == redis.Nil {
		return models.Token{}, fmt.Errorf("session_not_found")
	}
	if err != nil {
		return models.Token{}, err
	}

	var tokenData models.Token
	if err := json.Unmarshal([]byte(val), &tokenData); err != nil {
		return models.Token{}, err
	}
	return tokenData, nil
}

func (r *RedisParams) ExtendSession(ctx context.Context, sessionId, mappingKey string) error {
	pipe := r.client.Pipeline()
	pipe.Expire(ctx, sessionId, SessionDuration)
	pipe.Expire(ctx, mappingKey, SessionDuration)
	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisParams) DeleteSession(ctx context.Context, sessionId, mappingKey string) error {
	script := `
        local session_id = ARGV[1]
        local mapping_key = KEYS[1]
        
        redis.call("DEL", session_id)
        
        if redis.call("GET", mapping_key) == session_id then
            redis.call("DEL", mapping_key)
        end
        
        return 1
    `

	return r.client.Eval(ctx, script, []string{mappingKey}, sessionId).Err()
}

func (r *RedisParams) Close() error {
	return r.client.Close()
}
