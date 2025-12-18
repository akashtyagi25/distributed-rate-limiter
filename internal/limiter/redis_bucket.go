package limiter

import "github.com/redis/go-redis/v9"

type Redistokenbucket struct {
	rdb *redis.Client
	capacity
}