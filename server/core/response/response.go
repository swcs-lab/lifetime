package response

import "github.com/gofiber/fiber/v2"

// Envelope is the standard REST API JSON response structure.
type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

// Meta holds pagination metadata.
type Meta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// Success sends a 200 OK JSON response.
func Success(c *fiber.Ctx, data any, message ...string) error {
	msg := "OK"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return c.Status(fiber.StatusOK).JSON(Envelope{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

// Created sends a 201 Created JSON response.
func Created(c *fiber.Ctx, data any, message ...string) error {
	msg := "Created"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return c.Status(fiber.StatusCreated).JSON(Envelope{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

// Error sends an error JSON response with the given HTTP status code.
func Error(c *fiber.Ctx, status int, message string, code ...string) error {
	errCode := ""
	if len(code) > 0 {
		errCode = code[0]
	}
	return c.Status(status).JSON(Envelope{
		Success: false,
		Message: message,
		Error:   errCode,
	})
}
