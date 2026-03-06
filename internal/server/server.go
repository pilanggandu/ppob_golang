package server

import (
	"log"
	"os"
	"net/http"
	"time"

	"github.com/pilanggandu/ppob/internal/handlers"
	"github.com/redis/go-redis/v9"
	"context"
	"time"
)

func Run(addr string) error {
	// Initialize Redis client if REDIS_URL is provided
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://redis:6379"
	}
	var rdb *redis.Client
	if redisURL != "" {
		opt, err := redis.ParseURL(redisURL)
		if err != nil {
			log.Printf("warning: invalid REDIS_URL %v, using default addr: %v", err, "redis:6379")
			opt = &redis.Options{Addr: "redis:6379"}
		}
		rdb = redis.NewClient(opt)
		// ping to verify connectivity (short timeout)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := rdb.Ping(ctx).Err(); err != nil {
			log.Printf("warning: redis ping failed: %v", err)
		} else {
			handlers.SetRedisClient(rdb)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.RootHandler)
	mux.HandleFunc("/ping", handlers.PingHandler)
	mux.HandleFunc("/redis", handlers.RedisCounterHandler)

	srv := &http.Server{
		Addr:         addr,
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("Server is running on http://%s", addr)
	return srv.ListenAndServe()
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
