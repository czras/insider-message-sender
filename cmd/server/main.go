package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/spf13/viper"

	"github.com/czras/insider/pkg/app"
	"github.com/czras/insider/pkg/redis"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	viper.SetEnvPrefix("insider")
	viper.AutomaticEnv()

	redisAddr := viper.GetString("redis_addr")
	webhook := viper.GetString("sender_webhook")

	rc := redis.CreateClient(redisAddr)
	defer rc.Close()

	pong := rc.Ping(ctx)
	if pong.Err() != nil {
		log.Fatalf("failed to connect to Redis at %s\n", redisAddr)
	}

	p := &app.Processor{Redis: rc, Destination: webhook}
	p.Start()

	<-ctx.Done()

	p.Stop()
}
