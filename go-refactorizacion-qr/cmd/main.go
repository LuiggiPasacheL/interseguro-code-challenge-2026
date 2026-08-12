package main

import (
	"go-refactorizacion-qr/internal/handler"
	"go-refactorizacion-qr/internal/middleware"
	"log/slog"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	middlewareLogger "github.com/gofiber/fiber/v3/middleware/logger"
)

func main() {

	port, exists := os.LookupEnv("PORT")
	if !exists {
		port = "3000"
	}

	logger := slog.Default().With("port", port)

	if _, err := strconv.Atoi(port); err != nil {
		logger.Error("Puerto inválido, debe ser un número entero")
		os.Exit(1)
	}

	logger.Info("Inicializando proyecto de refactorización QR en Go")

	app := fiber.New()

	app.Use(middlewareLogger.New())

	// Middleware JWT (lee el secreto de la variable de entorno JWT_SECRET)
	jwtMiddleware := middleware.NewJWTMiddleware()

	app.Use(cors.New())

	// Endpoints de autenticación
	app.Post("/auth/register", handler.HandleRegister)
	app.Post("/auth/login", handler.HandleLogin)

	app.Get("/auth/verify", jwtMiddleware, handler.HandleVerify)

	// Proteger rutas /qr y /rotate
	app.Post("/qr", jwtMiddleware, handler.HandleQRRefactoring)
	app.Post("/rotate", jwtMiddleware, handler.HandleRotate)

	logger.Info("Escuchando en puerto")

	if err := app.Listen(":" + port); err != nil {
		logger.Error("Error ejecutando en puerto")
		os.Exit(1)
	}
}
