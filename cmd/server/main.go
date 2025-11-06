package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/viper"

	"github.com/czras/insider/pkg/app"
	"github.com/czras/insider/pkg/redis"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	viper.SetEnvPrefix("insider")
	viper.SetDefault("port", 8080)
	viper.AutomaticEnv()

	port := viper.GetInt("port")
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

	address := fmt.Sprintf(":%d", port)
	log.Println("listening on " + address)

	server := http.Server{Addr: address}

	http.Handle("/toggle", app.ToggleHandler{Processor: p})
	http.Handle("/listSent", app.ListHandler{Redis: rc})

	go func() {
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
		log.Println("Stopped serving new connections.")
	}()

	<-ctx.Done()

	p.Stop()

	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownRelease()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("HTTP shutdown error: %v", err)
	}
	log.Println("Graceful shutdown complete.")
}
