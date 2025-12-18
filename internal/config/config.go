package config

import "time"

type redisconfig struct {
	Addr     string
	Password string
	Db       int
	Timeout  time.Duration
}
func Newredisconfig()redisconfig{
	return redisconfig{
		Addr: "localhost:6379",
		Password: "",
		Db: 0,
		Timeout: 5 * time.Second,
	}
}
