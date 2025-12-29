package link

import (
	"GlobalAA/test/internal/mongo"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
)

type Handler struct {
	app        *fiber.App
	validator  *validator.Validate
	mongo      *mongo.DB
	collection *driver.Collection
}

func NewLinkHandler(app *fiber.App, validator *validator.Validate, mongo *mongo.DB, collection *driver.Collection) *Handler {
	return &Handler{
		app:        app,
		validator:  validator,
		mongo:      mongo,
		collection: collection,
	}
}

func (h *Handler) SetupLinkRoutes() {
	linkGroup := h.app.Group("/link")
	linkGroup.Post("/new", h.Create)
	linkGroup.Get("/:code", h.Redirect)
}
