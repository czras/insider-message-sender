package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	fetchInterval = 2 * time.Second
	messageCount  = 2

	streamKey = "insider:messages"
	listKey   = "insider:messages:sent"
)

type Processor struct {
	ticker      *time.Ticker
	done        chan any
	Redis       *redis.Client
	Destination string
	hc          http.Client
	wg          sync.WaitGroup
}

func (p *Processor) Start() {
	if p.done != nil {
		log.Println("Already processing")
		return
	}

	p.done = make(chan any)
	p.ticker = time.NewTicker(fetchInterval)

	log.Println("Starting...")
	p.wg.Go(p.process)
}

func (p *Processor) Stop() {
	if p.done == nil {
		log.Println("Already stopped")
		return
	}

	log.Println("Stopping...")

	close(p.done)
	p.wg.Wait()
}

func (p *Processor) process() {
	for {
		select {
		case <-p.done:
			p.done = nil
			p.ticker.Stop()
			p.ticker = nil
			return
		case t := <-p.ticker.C:
			log.Println("Tick at", t)
			p.fetchAndSendMessages(messageCount)
		}
	}
}

func (p *Processor) fetchAndSendMessages(count int64) {
	ctx, _ := context.WithTimeout(context.Background(), time.Second)

	result := p.Redis.XRangeN(ctx, streamKey, "-", "+", count)

	if result.Err() != nil {
		log.Printf("Failed to read from stream: %s", result.Err())
		return
	}

	for _, message := range result.Val() {
		log.Printf("fetched message: %+v", message)

		body := map[string]any{}
		body["to"] = message.Values["phone_number"]
		body["content"] = message.Values["content"]

		bodyBytes, _ := json.Marshal(body)
		resp, err := p.hc.Post(p.Destination, "application/json", bytes.NewBuffer(bodyBytes))
		if err != nil {
			log.Printf("Failed to send message: %s", err)
			continue
		}

		respBodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Printf("Failed to read response body: %s", err)
			continue
		}

		respBody := map[string]any{}
		err = json.Unmarshal(respBodyBytes, &respBody)
		if err != nil {
			log.Printf("Failed to unmarshal response body: %s\n  %s", err, string(respBodyBytes))
			continue
		}

		body["messageId"] = respBody["messageId"]
		bodyBytes, _ = json.Marshal(body)

		ctx, _ := context.WithTimeout(context.Background(), time.Second)
		result := p.Redis.RPush(ctx, listKey, string(bodyBytes))
		if result.Err() != nil {
			log.Printf("Failed to update sent list: %s", result.Err())
			continue
		}

		ctx, _ = context.WithTimeout(context.Background(), time.Second)
		result = p.Redis.XDel(ctx, streamKey, message.ID)
		if result.Err() != nil {
			log.Printf("Failed to delete sent message from stream: %s", result.Err())
			continue
		}

		log.Printf("Sent message. StreamID: %s, message: %+v", message.ID, body)
	}
}
