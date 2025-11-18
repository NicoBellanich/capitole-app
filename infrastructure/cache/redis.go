package cache

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client
var Ctx = context.Background()

func InitRedis() {
	addr := os.Getenv("REDIS_ADDR")

	RDB = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
	})

	_, err := RDB.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
}

func GetTTL() time.Duration {
	intervalStr := os.Getenv("REDIS_TTL_SECS")

	secs, err := strconv.Atoi(intervalStr)
	if err != nil {
		panic(fmt.Sprintf("invalid REDIS_TTL_SECS value: %v", err))
	}

	return time.Duration(secs) * time.Second

}
