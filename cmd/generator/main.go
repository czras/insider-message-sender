package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Zedran/neng"
	goredis "github.com/redis/go-redis/v9"

	"github.com/czras/insider/pkg/redis"
)

const (
	contentLimit        = 160
	defaultMessageCount = 10
	redisAddr           = "localhost:6379"
	streamKey           = "insider:messages"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rc := redis.CreateClient(redisAddr)
	defer rc.Close()

	pong := rc.Ping(ctx)
	if pong.Err() != nil {
		log.Fatalf("failed to connect to Redis at %s\n", redisAddr)
	}

	count := messageCount()
	finishedChan := make(chan any, 1)

	go func() {
		for range count {
			addMessageToStream(ctx, rc)
			time.Sleep(time.Second / 10)
		}
		finishedChan <- 1
	}()

	select {
	case <-ctx.Done():
		stop()
	case <-finishedChan:
	}
}

func messageCount() int {
	if len(os.Args) == 1 {
		return defaultMessageCount
	}

	count, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatalf("non integer argument: %s!\nUsage: generator [count of messages to generate]", os.Args[1])
	}

	return count
}

func addMessageToStream(ctx context.Context, rc *goredis.Client) {
	gen, _ := neng.DefaultGenerator(nil)
	phrase, _ := gen.Phrase("%tn %Nv the %ta %tn.")
	if len(phrase) > contentLimit {
		log.Printf("!!! Truncated content, original length: %d, truncated to: %d",
			len(phrase), contentLimit)
		phrase = phrase[:contentLimit]
	}
	phone_number := fmt.Sprintf("+3655%d", rand.Int()%900000+100000)
	message := map[string]string{
		"content":      phrase,
		"phone_number": phone_number,
	}

	resp := rc.XAdd(ctx, &goredis.XAddArgs{
		Stream: streamKey,
		ID:     "*",
		Values: message,
	})

	if resp.Err() != nil {
		log.Printf("Failed to add message: %s", resp.Err())
	} else {
		log.Printf("Added message with stream id: %s\n  %+v\n", resp.Val(), message)
	}
}
