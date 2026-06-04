package config

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

func (cfg Config) NewRedisClient() *redis.Client {
	connectionString := fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port) // ganti dengan connection string redis yang sesuai
	client := redis.NewClient(&redis.Options{
		Addr: connectionString,
	})

	// memastikan koneksi berhasil
	_, err := client.Ping(Ctx).Result()
	if err != nil {
		panic(err)
	}
	return client
}
