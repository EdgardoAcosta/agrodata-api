package cms

import (
	"context"

	"github.com/EdgardoAcosta/agrodata-api/internal/pagination"
	"gorm.io/gorm"
)

// CategoryRepository defines persistence for categories.
type CategoryRepository interface {
	List(ctx context.Context, query pagination.Query) ([]Category, int64, error)
	Create(ctx context.Context, category Category) (Category, error)
}

// ProductRepository defines persistence for products.
type ProductRepository interface {
	List(ctx context.Context, query pagination.Query) ([]Product, int64, error)
	Create(ctx context.Context, product Product) (Product, error)
}

// LabelRepository defines persistence for labels.
type LabelRepository interface {
	List(ctx context.Context, query pagination.Query) ([]Label, int64, error)
	Create(ctx context.Context, label Label) (Label, error)
}

// NewCategoryRepository returns a GORM-backed category repository.
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepo{db: db}
}

// NewProductRepository returns a GORM-backed product repository.
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepo{db: db}
}

// NewLabelRepository returns a GORM-backed label repository.
func NewLabelRepository(db *gorm.DB) LabelRepository {
	return &labelRepo{db: db}
}

type categoryRepo struct {
	db *gorm.DB
}

func (r *categoryRepo) List(ctx context.Context, query pagination.Query) ([]Category, int64, error) {
	var categories []Category
	var total int64

	db := r.db.WithContext(ctx).Model(&Category{})

	// Apply search filter if provided
	if query.Search != "" {
		search := "%" + query.Search + "%"
		db = db.Where("name LIKE ? OR description LIKE ?", search, search)
	}

	// Count total before pagination
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and sorting
	db = query.Apply(db)

	if err := db.Find(&categories).Error; err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}

func (r *categoryRepo) Create(ctx context.Context, category Category) (Category, error) {
	if err := r.db.WithContext(ctx).Create(&category).Error; err != nil {
		return Category{}, err
	}
	return category, nil
}

type productRepo struct {
	db *gorm.DB
}

func (r *productRepo) List(ctx context.Context, query pagination.Query) ([]Product, int64, error) {
	var products []Product
	var total int64

	db := r.db.WithContext(ctx).Model(&Product{})

	// Apply search filter if provided
	if query.Search != "" {
		search := "%" + query.Search + "%"
		db = db.Where("name LIKE ? OR description LIKE ? OR sku LIKE ? OR barcode LIKE ?", search, search, search, search)
	}

	// Count total before pagination
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and sorting
	db = query.Apply(db)

	// Preload relationships
	err := db.Preload("Categories").
		Preload("Labels").
		Preload("Pictures").
		Find(&products).Error
	if err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (r *productRepo) Create(ctx context.Context, product Product) (Product, error) {
	if err := r.db.WithContext(ctx).Create(&product).Error; err != nil {
		return Product{}, err
	}
	return product, nil
}

type labelRepo struct {
	db *gorm.DB
}

func (r *labelRepo) List(ctx context.Context, query pagination.Query) ([]Label, int64, error) {
	var labels []Label
	var total int64

	db := r.db.WithContext(ctx).Model(&Label{})

	// Apply search filter if provided
	if query.Search != "" {
		search := "%" + query.Search + "%"
		db = db.Where("name LIKE ? OR description LIKE ?", search, search)
	}

	// Count total before pagination
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and sorting
	db = query.Apply(db)

	if err := db.Find(&labels).Error; err != nil {
		return nil, 0, err
	}

	return labels, total, nil
}

func (r *labelRepo) Create(ctx context.Context, label Label) (Label, error) {
	if err := r.db.WithContext(ctx).Create(&label).Error; err != nil {
		return Label{}, err
	}
	return label, nil
}
