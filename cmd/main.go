package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/tky0065/go-ms-api-gateway/internal/config"
	"github.com/tky0065/go-ms-api-gateway/internal/middleware"
	"github.com/tky0065/go-ms-api-gateway/internal/proxy"
)

func main() {
	cfg := config.Load()

	// ── Logger setup ────────────────────────────────────────────────────────────
	if cfg.AppEnv == "development" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}
	log.Info().Str("service", "api-gateway").Str("port", cfg.HTTPPort).Msg("starting")

	// ── Fiber app ───────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:      "api-gateway",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		// Return structured JSON errors instead of plain text.
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// ── Global middleware ────────────────────────────────────────────────────────
	app.Use(recover.New())     // catch panics
	app.Use(requestid.New())   // X-Request-Id on every response
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format: "[${time}] ${status} ${method} ${path} ${latency} rid=${locals:requestid}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.RateLimitMax,
		Expiration: cfg.RateLimitExpiration,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		},
	}))

	// ── Health check (no auth required) ─────────────────────────────────────────
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "api-gateway"})
	})

	// ── Public routes (no JWT) ───────────────────────────────────────────────────
	// Auth endpoints are forwarded without JWT validation so users can login/register.
	v1 := app.Group("/api/v1")

	auth := v1.Group("/auth")
	auth.Post("/register", proxy.Forward(cfg.UserServiceURL))
	auth.Post("/login", proxy.Forward(cfg.UserServiceURL))

	// ── Protected routes (JWT required) ─────────────────────────────────────────
	protected := v1.Group("", middleware.JWTProtected(cfg.JWTPublicKeyPath))

	// /api/v1/users/* → user-service
	protected.All("/users/*", proxy.Forward(cfg.UserServiceURL))

	// /api/v1/projects/* → project-service
	protected.All("/projects/*", proxy.Forward(cfg.ProjectServiceURL))

	// /api/v1/tasks/* → task-service
	protected.All("/tasks/*", proxy.Forward(cfg.TaskServiceURL))

	// ── Graceful shutdown ────────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.HTTPPort)
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	<-quit
	log.Info().Msg("shutting down api-gateway")
	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		log.Error().Err(err).Msg("shutdown error")
	}
}

