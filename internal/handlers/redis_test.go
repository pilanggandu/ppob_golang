package handlers

import (
    "io"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    miniredis "github.com/alicebob/miniredis/v2"
    "github.com/redis/go-redis/v9"
    "context"
)

func TestRedisCounterHandler(t *testing.T) {
    // start in-memory redis
    s, err := miniredis.Run()
    if err != nil {
        t.Fatalf("failed to start miniredis: %v", err)
    }
    defer s.Close()

    // create redis client
    opt := &redis.Options{Addr: s.Addr()}
    client := redis.NewClient(opt)
    ctx := context.Background()
    if err := client.Ping(ctx).Err(); err != nil {
        t.Fatalf("redis ping failed: %v", err)
    }
    // inject into handlers
    SetRedisClient(client)

    // call handler twice and ensure counter increments
    for i := 1; i <= 2; i++ {
        req := httptest.NewRequest(http.MethodGet, "/redis", nil)
        rr := httptest.NewRecorder()
        RedisCounterHandler(rr, req)

        res := rr.Result()
        defer res.Body.Close()
        body, _ := io.ReadAll(res.Body)

        if res.StatusCode != http.StatusOK {
            t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusOK)
        }
        got := strings.TrimSpace(string(body))
        if got != "1" && i == 1 || got != "2" && i == 2 {
            t.Fatalf("body = %q; want %d", got, i)
        }
    }
}
