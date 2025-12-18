package main

import (
	"context"
	"distributed-rate-limiter/internal/config"
	"distributed-rate-limiter/internal/limiter"
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg := config.Newredisconfig()
	store:=limiter.Newredisstore(cfg.Addr,cfg.Password,cfg.Db)
	if err:=store.Ping(context.Background());err!=nil{
		log.Fatal("redis not connected",err)
	}
	fmt.Println("redis connected successfully")
	bucket:=limiter.NewTokenBucket(5,1)
	http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
if !bucket.Allow(){
	w.WriteHeader(http.StatusTooManyRequests)
	fmt.Fprintln(w,"rate limit exceeded")
	return
}
fmt.Fprintln(w,"request allowed")
	})
	fmt.Println("server running on :8080")
	http.ListenAndServe(":8080",nil)
}