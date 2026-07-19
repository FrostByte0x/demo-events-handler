package main

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type EventHandler struct {
	rdb *redis.Client
}

func New(rdb *redis.Client) *EventHandler {
	return &EventHandler{rdb: rdb}
}

func (h *EventHandler) HandleEvent(ctx context.Context, payload []byte) error {

}
