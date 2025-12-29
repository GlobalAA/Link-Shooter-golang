package app

import (
	"GlobalAA/test/internal/config"
	"GlobalAA/test/internal/link"
	"GlobalAA/test/internal/mongo"

	_ "GlobalAA/test/docs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/swagger/v2"
)

func New(cfg *config.Config, db *mongo.DB) *fiber.App {
	validator := validator.New(validator.WithRequiredStructEnabled())

	collection := db.GetCollection("links")

	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New())
	app.Use(recover.New())

	linkHandler := link.NewLinkHandler(app, validator, db, collection)
	linkHandler.SetupLinkRoutes()

	app.Get("/swagger/*", swagger.HandlerDefault)

	return app
}
