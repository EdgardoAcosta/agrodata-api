package warehouse

import (
	"context"
	"errors"
	"time"

	"github.com/EdgardoAcosta/agrodata-api/internal/pagination"
	"gorm.io/gorm"
)

// InventoryRepository defines persistence for inventory records.
type InventoryRepository interface {
	List(ctx context.Context, pq pagination.Query) ([]Inventory, int64, error)
	GetByID(ctx context.Context, id uint) (Inventory, error)
	GetByBarcode(ctx context.Context, barcode string) (Inventory, error)
	GetByProductAndLocation(ctx context.Context, productID uint, location string) (Inventory, error)
	Create(ctx context.Context, record Inventory) (Inventory, error)
	Update(ctx context.Context, record Inventory) (Inventory, error)
	Delete(ctx context.Context, id uint) error
	Upsert(ctx context.Context, record Inventory) (Inventory, error)
}

// CycleCountRepository defines persistence for cycle count sessions and items.
type CycleCountRepository interface {
	// Session operations
	ListSessions(ctx context.Context, pq pagination.Query) ([]CycleCountSession, int64, error)
	GetSessionByID(ctx context.Context, id uint) (CycleCountSession, error)
	CreateSession(ctx context.Context, session CycleCountSession) (CycleCountSession, error)
	UpdateSession(ctx context.Context, session CycleCountSession) (CycleCountSession, error)
	DeleteSession(ctx context.Context, id uint) error
	CompleteSession(ctx context.Context, id uint) error

	// Item operations
	ListItemsBySession(ctx context.Context, sessionID uint, pq pagination.Query) ([]CycleCountItem, int64, error)
	GetItemByID(ctx context.Context, id uint) (CycleCountItem, error)
	CreateItem(ctx context.Context, item CycleCountItem) (CycleCountItem, error)
	UpdateItem(ctx context.Context, item CycleCountItem) (CycleCountItem, error)
	DeleteItem(ctx context.Context, id uint) error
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

func (r *inventoryRepo) List(ctx context.Context, pq pagination.Query) ([]Inventory, int64, error) {
	var records []Inventory
	var total int64

	query := r.db.WithContext(ctx).Model(&Inventory{})

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := pq.Apply(query).Order("updated_at DESC").Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

func (r *inventoryRepo) GetByID(ctx context.Context, id uint) (Inventory, error) {
	var record Inventory
	if err := r.db.WithContext(ctx).First(&record, id).Error; err != nil {
		return Inventory{}, err
	}
	return record, nil
}

func (r *inventoryRepo) GetByBarcode(ctx context.Context, barcode string) (Inventory, error) {
	var record Inventory
	if err := r.db.WithContext(ctx).Where("barcode = ?", barcode).First(&record).Error; err != nil {
		return Inventory{}, err
	}
	return record, nil
}

func (r *inventoryRepo) GetByProductAndLocation(ctx context.Context, productID uint, location string) (Inventory, error) {
	var record Inventory
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND location = ?", productID, location).
		First(&record).Error
	if err != nil {
		return Inventory{}, err
	}
	return record, nil
}

func (r *inventoryRepo) Create(ctx context.Context, record Inventory) (Inventory, error) {
	record.LastCounted = time.Now()
	if err := r.db.WithContext(ctx).Create(&record).Error; err != nil {
		return Inventory{}, err
	}
	return record, nil
}

func (r *inventoryRepo) Update(ctx context.Context, record Inventory) (Inventory, error) {
	record.LastCounted = time.Now()
	if err := r.db.WithContext(ctx).Save(&record).Error; err != nil {
		return Inventory{}, err
	}
	return record, nil
}

func (r *inventoryRepo) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&Inventory{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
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

// Session operations
func (r *cycleCountRepo) ListSessions(ctx context.Context, pq pagination.Query) ([]CycleCountSession, int64, error) {
	var sessions []CycleCountSession
	var total int64

	query := r.db.WithContext(ctx).Model(&CycleCountSession{})

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := pq.Apply(query).Preload("Items").Order("started_at DESC").Find(&sessions).Error; err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}

func (r *cycleCountRepo) GetSessionByID(ctx context.Context, id uint) (CycleCountSession, error) {
	var session CycleCountSession
	if err := r.db.WithContext(ctx).Preload("Items").First(&session, id).Error; err != nil {
		return CycleCountSession{}, err
	}
	return session, nil
}

func (r *cycleCountRepo) CreateSession(ctx context.Context, session CycleCountSession) (CycleCountSession, error) {
	if err := r.db.WithContext(ctx).Create(&session).Error; err != nil {
		return CycleCountSession{}, err
	}
	return session, nil
}

func (r *cycleCountRepo) UpdateSession(ctx context.Context, session CycleCountSession) (CycleCountSession, error) {
	if err := r.db.WithContext(ctx).Save(&session).Error; err != nil {
		return CycleCountSession{}, err
	}
	return session, nil
}

func (r *cycleCountRepo) DeleteSession(ctx context.Context, id uint) error {
	// Delete associated items first
	if err := r.db.WithContext(ctx).Where("session_id = ?", id).Delete(&CycleCountItem{}).Error; err != nil {
		return err
	}

	result := r.db.WithContext(ctx).Delete(&CycleCountSession{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *cycleCountRepo) CompleteSession(ctx context.Context, id uint) error {
	now := time.Now()
	result := r.db.WithContext(ctx).
		Model(&CycleCountSession{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       "completed",
			"completed_at": now,
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Item operations
func (r *cycleCountRepo) ListItemsBySession(ctx context.Context, sessionID uint, pq pagination.Query) ([]CycleCountItem, int64, error) {
	var items []CycleCountItem
	var total int64

	query := r.db.WithContext(ctx).Model(&CycleCountItem{}).Where("session_id = ?", sessionID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := pq.Apply(query).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *cycleCountRepo) GetItemByID(ctx context.Context, id uint) (CycleCountItem, error) {
	var item CycleCountItem
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return CycleCountItem{}, err
	}
	return item, nil
}

func (r *cycleCountRepo) CreateItem(ctx context.Context, item CycleCountItem) (CycleCountItem, error) {
	if err := r.db.WithContext(ctx).Create(&item).Error; err != nil {
		return CycleCountItem{}, err
	}
	return item, nil
}

func (r *cycleCountRepo) UpdateItem(ctx context.Context, item CycleCountItem) (CycleCountItem, error) {
	// Calculate variance if counted quantity is provided
	if item.CountedQty != nil {
		variance := *item.CountedQty - item.ExpectedQty
		item.Variance = &variance
		now := time.Now()
		item.CountedAt = &now
		item.Status = "completed"
	}

	if err := r.db.WithContext(ctx).Save(&item).Error; err != nil {
		return CycleCountItem{}, err
	}
	return item, nil
}

func (r *cycleCountRepo) DeleteItem(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&CycleCountItem{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
