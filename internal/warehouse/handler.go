package warehouse

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/EdgardoAcosta/agrodata-api/internal/pagination"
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
	// Inventory routes
	inventory := router.Group("/inventory")
	inventory.Get("/", h.listInventory)
	inventory.Get("/barcode/:code", h.getInventoryByBarcode)
	inventory.Get("/:id", h.getInventoryByID)
	inventory.Post("/", h.createInventory)
	inventory.Put("/:id", h.updateInventory)
	inventory.Delete("/:id", h.deleteInventory)
	inventory.Post("/upsert", h.upsertInventory)

	// Cycle count routes
	cycleCount := router.Group("/inventory/cycle-count")

	// Session routes
	cycleCount.Get("/sessions", h.listSessions)
	cycleCount.Get("/sessions/:id", h.getSessionByID)
	cycleCount.Post("/sessions", h.createSession)
	cycleCount.Put("/sessions/:id", h.updateSession)
	cycleCount.Delete("/sessions/:id", h.deleteSession)
	cycleCount.Post("/sessions/:id/complete", h.completeSession)

	// Item routes
	cycleCount.Get("/sessions/:sessionId/items", h.listItemsBySession)
	cycleCount.Get("/items/:id", h.getItemByID)
	cycleCount.Post("/items", h.createItem)
	cycleCount.Put("/items/:id", h.updateItem)
	cycleCount.Delete("/items/:id", h.deleteItem)
}

// Inventory handlers
func (h *Handler) listInventory(c *fiber.Ctx) error {
	pq := pagination.Parse(c)
	response, err := h.service.ListInventory(c.Context(), pq)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": response})
}

func (h *Handler) getInventoryByID(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	item, err := h.service.GetInventoryByID(c.Context(), id)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": item})
}

func (h *Handler) getInventoryByBarcode(c *fiber.Ctx) error {
	barcode := c.Params("code")

	item, err := h.service.GetInventoryByBarcode(c.Context(), barcode)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": item})
}

func (h *Handler) createInventory(c *fiber.Ctx) error {
	var payload InventoryInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid inventory payload"))
	}

	record, err := h.service.CreateInventory(c.Context(), payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"data": record})
}

func (h *Handler) updateInventory(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	var payload InventoryUpdateInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid inventory payload"))
	}

	record, err := h.service.UpdateInventory(c.Context(), id, payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": record})
}

func (h *Handler) deleteInventory(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	if err := h.service.DeleteInventory(c.Context(), id); err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "inventory deleted successfully"})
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

// Cycle count session handlers
func (h *Handler) listSessions(c *fiber.Ctx) error {
	pq := pagination.Parse(c)
	response, err := h.service.ListSessions(c.Context(), pq)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": response})
}

func (h *Handler) getSessionByID(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	session, err := h.service.GetSessionByID(c.Context(), id)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": session})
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

func (h *Handler) updateSession(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	var payload CycleCountSessionUpdateInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid cycle count payload"))
	}

	session, err := h.service.UpdateSession(c.Context(), id, payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": session})
}

func (h *Handler) deleteSession(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	if err := h.service.DeleteSession(c.Context(), id); err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "session deleted successfully"})
}

func (h *Handler) completeSession(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	if err := h.service.CompleteSession(c.Context(), id); err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "session completed successfully"})
}

// Cycle count item handlers
func (h *Handler) listItemsBySession(c *fiber.Ctx) error {
	sessionID, err := parseID(c.Params("sessionId"))
	if err != nil {
		return writeError(c, err)
	}

	pq := pagination.Parse(c)
	response, err := h.service.ListItemsBySession(c.Context(), sessionID, pq)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": response})
}

func (h *Handler) getItemByID(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	item, err := h.service.GetItemByID(c.Context(), id)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": item})
}

func (h *Handler) createItem(c *fiber.Ctx) error {
	var payload CycleCountItemInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid cycle count item payload"))
	}

	item, err := h.service.CreateItem(c.Context(), payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"data": item})
}

func (h *Handler) updateItem(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	var payload CycleCountItemUpdateInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid cycle count item payload"))
	}

	item, err := h.service.UpdateItem(c.Context(), id, payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": item})
}

func (h *Handler) deleteItem(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}

	if err := h.service.DeleteItem(c.Context(), id); err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "item deleted successfully"})
}

// Helper functions
func parseID(param string) (uint, error) {
	id, err := strconv.ParseUint(param, 10, 32)
	if err != nil {
		return 0, errors.New("invalid id parameter")
	}
	return uint(id), nil
}

func writeError(c *fiber.Ctx, err error) error {
	return c.Status(http.StatusBadRequest).JSON(fiber.Map{
		"error": err.Error(),
	})
}
