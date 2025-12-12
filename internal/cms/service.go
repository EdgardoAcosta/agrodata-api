package cms

import (
	"context"
	"errors"
	"strings"

	"github.com/EdgardoAcosta/agrodata-api/internal/pagination"
)

// Service exposes CMS use cases.
type Service struct {
	categories CategoryRepository
	products   ProductRepository
	labels     LabelRepository
}

// NewService constructs a Service.
func NewService(categoryRepo CategoryRepository, productRepo ProductRepository, labelRepo LabelRepository) *Service {
	return &Service{
		categories: categoryRepo,
		products:   productRepo,
		labels:     labelRepo,
	}
}

// CategoryInput represents the payload to create a category.
type CategoryInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ProductInput represents the payload to create a product.
type ProductInput struct {
	Name             string   `json:"name"`
	Slug             string   `json:"slug"`
	Description      string   `json:"description"`
	ShortDescription string   `json:"short_description"`
	Price            float64  `json:"price"`
	Currency         string   `json:"currency"`
	InStock          bool     `json:"in_stock"`
	Featured         bool     `json:"featured"`
	Image            string   `json:"image"`
	Barcode          string   `json:"barcode"`
	SKU              string   `json:"sku"`
	CategoryIDs      []uint   `json:"category_ids"`
	LabelIDs         []uint   `json:"label_ids"`
	SEOKeywords      []string `json:"seo_keywords"`
}

// LabelInput represents the payload to create a label.
type LabelInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ListCategories retrieves all categories with pagination.
func (s *Service) ListCategories(ctx context.Context, query pagination.Query) ([]Category, int64, error) {
	return s.categories.List(ctx, query)
}

// CreateCategory validates and stores a new category.
func (s *Service) CreateCategory(ctx context.Context, input CategoryInput) (Category, error) {
	if strings.TrimSpace(input.Name) == "" {
		return Category{}, errors.New("name is required")
	}

	category := Category{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
	}

	return s.categories.Create(ctx, category)
}

// ListProducts returns all products with basic relationships preloaded.
func (s *Service) ListProducts(ctx context.Context, query pagination.Query) ([]Product, int64, error) {
	return s.products.List(ctx, query)
}

// CreateProduct validates and stores a new product.
func (s *Service) CreateProduct(ctx context.Context, input ProductInput) (Product, error) {
	if strings.TrimSpace(input.Name) == "" {
		return Product{}, errors.New("name is required")
	}

	product := Product{
		Name:             strings.TrimSpace(input.Name),
		Slug:             strings.TrimSpace(input.Slug),
		Description:      strings.TrimSpace(input.Description),
		ShortDescription: strings.TrimSpace(input.ShortDescription),
		Price:            input.Price,
		Currency:         strings.TrimSpace(input.Currency),
		InStock:          input.InStock,
		Featured:         input.Featured,
		Image:            strings.TrimSpace(input.Image),
		Barcode:          strings.TrimSpace(input.Barcode),
		SKU:              strings.TrimSpace(input.SKU),
	}

	if len(input.CategoryIDs) > 0 {
		product.Categories = make([]Category, len(input.CategoryIDs))
		for i, id := range input.CategoryIDs {
			product.Categories[i] = Category{ID: id}
		}
	}

	if len(input.LabelIDs) > 0 {
		product.Labels = make([]Label, len(input.LabelIDs))
		for i, id := range input.LabelIDs {
			product.Labels[i] = Label{ID: id}
		}
	}

	if len(input.SEOKeywords) > 0 {
		product.SEOKeywords = make([]ProductSEOKeyword, len(input.SEOKeywords))
		for i, keyword := range input.SEOKeywords {
			product.SEOKeywords[i] = ProductSEOKeyword{Keyword: strings.TrimSpace(keyword)}
		}
	}

	return s.products.Create(ctx, product)
}

// ListLabels retrieves all labels with pagination.
func (s *Service) ListLabels(ctx context.Context, query pagination.Query) ([]Label, int64, error) {
	return s.labels.List(ctx, query)
}

// CreateLabel validates and stores a new label.
func (s *Service) CreateLabel(ctx context.Context, input LabelInput) (Label, error) {
	if strings.TrimSpace(input.Name) == "" {
		return Label{}, errors.New("name is required")
	}

	label := Label{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
	}

	return s.labels.Create(ctx, label)
}
