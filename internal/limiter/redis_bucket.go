package limiter

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redistokenbucket struct {
	rdb *redis.Client
	capacity float64
	refillrate float64
}
func Newredistokenbucket(rdb *redis.Client,capacity,refillrate float64)*Redistokenbucket{
	return &Redistokenbucket{
		rdb: rdb,
		capacity: capacity,
		refillrate: refillrate,
	}
}
func (b *Redistokenbucket)Allow(ctx context.Context,key string)(bool,error){
	rediskey:=fmt.Sprintf("rate_limit:%s",key)
	now:=float64(time.Now().Unix())
	data,err:=b.rdb.HGetAll(ctx,rediskey).Result()
	if err!=nil{
		return false,err
	}
	var tokens float64
	var lastrefill float64
	if len(data)==0{
		tokens=b.capacity -1
		lastrefill =now
	}else{
		tokens,_=strconv.ParseFloat(data["tokens"],64)
		lastrefill,_=strconv.ParseFloat(data["last_refill"],64)
		
	}
}