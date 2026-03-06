package handlers

import (
	"fmt"
	"net/http"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func SetRedisClient(c *redis.Client) {
	rdb = c
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, World!")
}

func PingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "pong")
}

// RedisCounterHandler increments a counter in Redis and returns the value.
func RedisCounterHandler(w http.ResponseWriter, r *http.Request) {
	if rdb == nil {
		http.Error(w, "redis not configured", http.StatusInternalServerError)
		return
	}
	cnt, err := rdb.Incr(r.Context(), "ppob:counter").Result()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "%d", cnt)
}
