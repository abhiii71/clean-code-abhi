package userauth

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

type RedisEntity interface {
	Set(key string, value interface{}, expire time.Duration) (string, error)
	Get(key string) (any, error)
	Del(key string) (interface{}, error)
	GetInt(key string) (int, error)
	IncrBy(key string, value int64) (uint64, error)
	ExpireAt(key string, time time.Time) bool
}

type redisConn struct {
	conn *redis.Client
}

func NewRedisEntity(rdb *redis.Client) RedisEntity {
	return &redisConn{conn: rdb}
}

func (r *redisConn) Set(key string, value interface{}, expire time.Duration) (string, error) {
	val, err := r.conn.Set(ctx, key, value, expire).Result()
	return val, err
}

func (r *redisConn) Get(key string) (any, error) {
	val, err := r.conn.Get(ctx, key).Result()
	return val, err
}

func (r *redisConn) Del(key string) (interface{}, error) {
	val, err := r.conn.Del(ctx, key).Result()
	return val, err
}

func (r *redisConn) GetInt(key string) (int, error) {
	val, err := r.conn.Get(ctx, key).Int()
	return val, err
}

// Increase the number of requests
func (r *redisConn) IncrBy(key string, value int64) (uint64, error) {
	val, err := r.conn.IncrBy(ctx, key, value).Uint64()
	return val, err
}

// Expire time
func (r *redisConn) ExpireAt(key string, time time.Time) bool {
	val := r.conn.ExpireAt(ctx, key, time).Val()
	return val
}
