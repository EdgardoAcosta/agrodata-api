package cms

import (
	"errors"
	"net/http"

	"github.com/EdgardoAcosta/agrodata-api/internal/pagination"
	"github.com/gofiber/fiber/v2"
)

// Handler wires CMS services to HTTP endpoints.
type Handler struct {
	service *Service
}

// NewHandler constructs a Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes binds CMS routes under the provided router group.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/categories", h.listCategories)
	router.Post("/categories", h.createCategory)
	router.Get("/products", h.listProducts)
	router.Post("/products", h.createProduct)
	router.Get("/labels", h.listLabels)
	router.Post("/labels", h.createLabel)
}

func (h *Handler) listCategories(c *fiber.Ctx) error {
	query := pagination.Parse(c)
	items, total, err := h.service.ListCategories(c.Context(), query)
	if err != nil {
		return writeError(c, err)
	}

	response := query.BuildResponse(items, total)
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": response})
}

func (h *Handler) createCategory(c *fiber.Ctx) error {
	var payload CategoryInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid category payload"))
	}

	category, err := h.service.CreateCategory(c.Context(), payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"data": category})
}

func (h *Handler) listProducts(c *fiber.Ctx) error {
	query := pagination.Parse(c)
	items, total, err := h.service.ListProducts(c.Context(), query)
	if err != nil {
		return writeError(c, err)
	}

	response := query.BuildResponse(items, total)
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": response})
}

func (h *Handler) createProduct(c *fiber.Ctx) error {
	var payload ProductInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid product payload"))
	}

	product, err := h.service.CreateProduct(c.Context(), payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"data": product})
}

func (h *Handler) listLabels(c *fiber.Ctx) error {
	query := pagination.Parse(c)
	labels, total, err := h.service.ListLabels(c.Context(), query)
	if err != nil {
		return writeError(c, err)
	}
	response := query.BuildResponse(labels, total)
	return c.JSON(response)
}

func (h *Handler) createLabel(c *fiber.Ctx) error {
	var payload LabelInput
	if err := c.BodyParser(&payload); err != nil {
		return writeError(c, errors.New("invalid label payload"))
	}

	label, err := h.service.CreateLabel(c.Context(), payload)
	if err != nil {
		return writeError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"data": label})
}

func writeError(c *fiber.Ctx, err error) error {
	return c.Status(http.StatusBadRequest).JSON(fiber.Map{
		"error": err.Error(),
	})
}
