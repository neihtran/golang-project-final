package main

import (
	"fmt"
	"os"
	"time"
	"todo-app/config"
	"todo-app/delivery/http"
	"todo-app/delivery/http/middleware"
	"todo-app/repository/mysql"
	"todo-app/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		ProxyHeader:  "X-Forwarded-For",
	})
	app.Use(middleware.Recovery())
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format: "[${time}] ${status} - ${method} ${path} (${latency})\n",
	}))

	// Rate limiting: 50 requests per 1 minute per IP
	app.Use(limiter.New(limiter.Config{
		Max:        50,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests, please try again later.",
			})
		},
	}))

	db := config.InitDB(cfg.Database)

	userRepo := mysql.NewUserRepository(db)
	userUC := usecase.NewUserUsecase(userRepo, cfg.JWT)
	http.NewUserHandler(app, userUC)

	taskRepo := mysql.NewTaskMysqlRepo(db)
	taskUC := usecase.NewTaskUsecase(taskRepo)
	http.NewTaskHandler(app, taskUC, cfg.JWT.Secret)

	app.Listen(fmt.Sprintf(":%s", cfg.App.Port))
}
