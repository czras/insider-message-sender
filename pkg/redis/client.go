package redis

import (
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

func CreateClient(addr string) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: addr,
		// eliminate info log via
		// https://github.com/redis/go-redis/issues/3536#issuecomment-3449792377
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode: maintnotifications.ModeDisabled,
		},
	})
}
