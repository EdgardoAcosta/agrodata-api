package warehouse

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// Handler wires warehouse services to HTTP endpoints.
type Handler struct {
	service *Service
}

// NewHandler constructs a Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes binds warehouse routes under the provided router group.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/inventory", h.listInventory)
	router.Post("/inventory", h.upsertInventory)

	cc := router.Group("/cycle-count")
	cc.Get("/sessions", h.listSessions)
	cc.Post("/sessions", h.createSession)
}

func (h *Handler) listInventory(c *fiber.Ctx) error {
	items, err := h.service.ListInventory(c.Context())
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

func (h *Handler) upsertInventory(c *fiber.Ctx) error {
	var payload InventoryInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid inventory payload"))
	}

	record, err := h.service.UpsertInventory(c.Context(), payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"data": record})
}

func (h *Handler) listSessions(c *fiber.Ctx) error {
	items, err := h.service.ListSessions(c.Context())
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

func (h *Handler) createSession(c *fiber.Ctx) error {
	var payload CycleCountSessionInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid cycle count payload"))
	}

	session, err := h.service.CreateSession(c.Context(), payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"data": session})
}

func writeError(c *fiber.Ctx, err error) error {
	return c.Status(http.StatusBadRequest).JSON(fiber.Map{
		"error": err.Error(),
	})
}
