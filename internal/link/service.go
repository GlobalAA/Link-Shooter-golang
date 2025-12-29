package link

import (
	"errors"
	"strings"
	"time"

	er "GlobalAA/test/internal/errors"
	"GlobalAA/test/internal/mongo"
	"GlobalAA/test/internal/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	linkTTL       = 3 * time.Hour
	extendLinkTTL = 2 * time.Hour
)

type Body struct {
	OriginalURL string `json:"original_url" validate:"required,url"`
	SingleUse   bool   `json:"single"`
}

// CreateLink godoc
// @Summary      Create short link
// @Description  Generates a short link from the original URL. If a link already exists, returns existing short link.
// @Tags         Links
// @Accept       json
// @Produce      json
// @Param        body  body      Body  true  "Original URL to shorten"
// @Success      201   {object}  map[string]string  "Created"
// @Success      200   {object}  map[string]string  "Already exists"
// @Failure      400   {object}  map[string]string  "Bad request"
// @Failure      500   {object}  map[string]string  "Internal server error"
// @Router       /link/new [post]
func (h *Handler) Create(c fiber.Ctx) error {
	var body Body
	if err := c.Bind().Body(&body); err != nil {
		log.Error("parse body:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json"})
	}

	if err := h.validator.Struct(body); err != nil {
		if fe := er.FormatValidationError(err); fe != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fe)
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	link, err := h.mongo.GetByLink(ctx, h.collection, &body.OriginalURL)
	if err != nil && !errors.Is(err, driver.ErrNoDocuments) {
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": err.Error()})
	}

	if link != nil {
		return c.JSON(fiber.Map{"url": link.ShortLink})
	}

	shortLink, err := utils.GenerateShortLink(body.OriginalURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": err.Error()})
	}

	now := time.Now().UTC()

	newLink := mongo.Link{
		Link:        body.OriginalURL,
		ShortLink:   shortLink,
		SingleUse:   body.SingleUse,
		ExpiresTime: now.Add(linkTTL),
		CreatedAt:   now,
	}

	if err := h.mongo.Insert(ctx, h.collection, &newLink); err != nil {
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"url": shortLink})
}

// RedirectLink godoc
// @Summary      Redirect to original URL
// @Description  Finds the original URL by the short code and performs HTTP redirect.
// @Tags         Links
// @Accept       json
// @Produce      plain
// @Param        code  path  string  true  "Short code"
// @Success      302   "Redirect to original URL"
// @Failure      404   {object}  map[string]string  "Not Found"
// @Failure      500   {object}  map[string]string  "Internal server error"
// @Router       /link/{code} [get]
func (h *Handler) Redirect(c fiber.Ctx) error {
	shortCode := strings.TrimSpace(c.Params("code"))
	ctx := c.Context()

	link, err := h.mongo.GetByShortLink(ctx, h.collection, &shortCode)
	if err != nil {
		if errors.Is(err, driver.ErrNoDocuments) {
			return c.SendStatus(fiber.StatusNotFound)
		}
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": err.Error()})
	}

	now := time.Now().UTC()

	if link.ExpiresTime.Before(now) {
		_ = h.mongo.Delete(ctx, h.collection, &shortCode)
		return c.SendStatus(fiber.StatusNotFound)
	}

	if link.SingleUse {
		if err := h.mongo.Delete(ctx, h.collection, &shortCode); err != nil {
			return c.Status(fiber.StatusInternalServerError).
				JSON(fiber.Map{"error": err.Error()})
		}
	} else {
		update := map[string]any{
			"expires_time": link.ExpiresTime.Add(extendLinkTTL),
		}
		if err := h.mongo.Update(ctx, h.collection, &shortCode, &update); err != nil {
			return c.Status(fiber.StatusInternalServerError).
				JSON(fiber.Map{"error": err.Error()})
		}
	}

	return c.Redirect().To(link.Link)
}
