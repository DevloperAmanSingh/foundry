package logs

import (
	"context"

	"github.com/gofiber/websocket/v2"
	"github.com/redis/go-redis/v9"
)

type WSHandler struct {
	redis *redis.Client
}

func NewWSHandler(redis *redis.Client) *WSHandler {
	return &WSHandler{redis: redis}
}

func (h *WSHandler) Handle(c *websocket.Conn) {
	deploymentID := c.Params("id")
	if deploymentID == "" {
		_ = c.WriteMessage(websocket.TextMessage, []byte("missing deployment id"))
		return
	}

	ctx := context.Background()
	pubsub := h.redis.Subscribe(ctx, "logs:"+deploymentID)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for msg := range ch {
		if err := c.WriteMessage(websocket.TextMessage, []byte(msg.Payload)); err != nil {
			return
		}
	}
}
