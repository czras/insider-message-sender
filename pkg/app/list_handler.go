package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type ListHandler struct {
	Redis *redis.Client
}

func (h ListHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" && req.Method != "HEAD" {
		log.Printf("%s /listSent received, MethodNotAllowed\n", req.Method)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if req.Method == "HEAD" {
		w.WriteHeader(http.StatusOK)
		return
	}

	ctx, _ := context.WithTimeout(context.Background(), time.Second)
	result := h.Redis.LRange(ctx, listKey, 0, -1)

	w.Header().Add("Content-Type", "application/json")
	fmt.Fprintf(w, "[%s]", strings.Join(result.Val(), ","))
}
