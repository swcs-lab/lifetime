package realtime

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

// WebSocketUpgradeMiddleware ensures the request is a valid WebSocket upgrade.
func WebSocketUpgradeMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	}
}

// HotReloadWebSocketHandler sends the current server boot_id and holds the socket open until server restart.
func HotReloadWebSocketHandler(bootID string) fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		payload, _ := json.Marshal(map[string]string{
			"type":    "hello",
			"boot_id": bootID,
		})
		if err := c.WriteMessage(websocket.TextMessage, payload); err != nil {
			return
		}
		for {
			if _, _, err := c.ReadMessage(); err != nil {
				break
			}
		}
	})
}
