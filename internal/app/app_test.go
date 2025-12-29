package app

import (
	"GlobalAA/test/internal/config"
	"GlobalAA/test/internal/mongo"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
)

func setupApp(t *testing.T) (*fiber.App, *mongo.DB) {
	cfg := config.Config{
		MongoDB: "mongodb+srv://main:QvKgzj1zEZNR4QFS@linkshorter.ntp53ja.mongodb.net/",
	}

	db := mongo.DB{}
	err := db.Connect(&cfg.MongoDB)
	if err != nil {
		t.Fatalf("failed to connect to MongoDB: %v", err)
	}

	return New(&cfg, &db), &db
}

func TestLink(t *testing.T) {
	app, db := setupApp(t)
	defer db.Disconnect()

	createRequestData := map[string]any{
		"original_url": "https://example.com",
		"single":       false,
	}

	body, err := json.Marshal(createRequestData)
	if err != nil {
		t.Fatalf("error marshaling request data: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/link/new", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{
		Timeout:       -1,
		FailOnTimeout: false,
	})
	if err != nil {
		t.Errorf("error making request: %v", err)
	}
	defer resp.Body.Close()

	assert.NotEqual(t, 500, resp.StatusCode)
	assert.NotEqual(t, 400, resp.StatusCode)

	var respData map[string]any

	if err = json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		t.Fatalf("error decoding response body: %v", err)
	}

	isUrl := assert.Contains(t, respData, "url")

	if isUrl {
		urlCode := respData["url"].(string)

		redirectReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/link/%s", urlCode), nil)

		redirectResp, err := app.Test(redirectReq, fiber.TestConfig{
			Timeout:       -1,
			FailOnTimeout: false,
		})

		if err != nil {
			t.Errorf("error making redirect request: %v", err)
		}
		assert.Equal(t, 303, redirectResp.StatusCode)
	}

}
