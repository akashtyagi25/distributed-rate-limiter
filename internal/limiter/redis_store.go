package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisstore struct {
	client *redis.Client
}
func Newredisstore(addr,password string,db int)*redisstore{
	rdb:=redis.NewClient(&redis.Options{
		Addr: addr,
		Password: password,
		DB: db,
	})
	return &redisstore{
		client: rdb,
	}
}
func (r *redisstore)Ping(ctx context.Context)error{
	ctx,cancel:=context.WithTimeout(ctx,2*time.Second)
	defer cancel()
	return r.client.Ping(ctx).Err()
}