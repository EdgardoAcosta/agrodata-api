package warehouse

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// InventoryRepository defines persistence for inventory records.
type InventoryRepository interface {
	List(ctx context.Context) ([]Inventory, error)
	Upsert(ctx context.Context, record Inventory) (Inventory, error)
}

// CycleCountRepository defines persistence for cycle count sessions.
type CycleCountRepository interface {
	ListSessions(ctx context.Context) ([]CycleCountSession, error)
	CreateSession(ctx context.Context, session CycleCountSession) (CycleCountSession, error)
}

// NewInventoryRepository returns a GORM-backed inventory repository.
func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepo{db: db}
}

// NewCycleCountRepository returns a GORM-backed cycle count repository.
func NewCycleCountRepository(db *gorm.DB) CycleCountRepository {
	return &cycleCountRepo{db: db}
}

type inventoryRepo struct {
	db *gorm.DB
}

func (r *inventoryRepo) List(ctx context.Context) ([]Inventory, error) {
	var records []Inventory
	if err := r.db.WithContext(ctx).Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *inventoryRepo) Upsert(ctx context.Context, record Inventory) (Inventory, error) {
	var existing Inventory
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND location = ?", record.ProductID, record.Location).
		First(&existing).Error

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		record.LastCounted = time.Now()
		if err := r.db.WithContext(ctx).Create(&record).Error; err != nil {
			return Inventory{}, err
		}
		return record, nil
	case err != nil:
		return Inventory{}, err
	default:
		existing.Quantity = record.Quantity
		existing.LastCounted = time.Now()
		existing.UpdatedAt = time.Now()
		if err := r.db.WithContext(ctx).Save(&existing).Error; err != nil {
			return Inventory{}, err
		}
		return existing, nil
	}
}

type cycleCountRepo struct {
	db *gorm.DB
}

func (r *cycleCountRepo) ListSessions(ctx context.Context) ([]CycleCountSession, error) {
	var sessions []CycleCountSession
	if err := r.db.WithContext(ctx).Preload("Items").Find(&sessions).Error; err != nil {
		return nil, err
	}
	return sessions, nil
}

func (r *cycleCountRepo) CreateSession(ctx context.Context, session CycleCountSession) (CycleCountSession, error) {
	if err := r.db.WithContext(ctx).Create(&session).Error; err != nil {
		return CycleCountSession{}, err
	}
	return session, nil
}
