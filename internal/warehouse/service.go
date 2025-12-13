package warehouse

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/EdgardoAcosta/agrodata-api/internal/pagination"
)

// Service exposes warehouse use cases.
type Service struct {
	inventory   InventoryRepository
	cycleCounts CycleCountRepository
}

// NewService constructs a warehouse Service.
func NewService(inventoryRepo InventoryRepository, cycleCountRepo CycleCountRepository) *Service {
	return &Service{
		inventory:   inventoryRepo,
		cycleCounts: cycleCountRepo,
	}
}

// InventoryInput represents the payload to create or update inventory.
type InventoryInput struct {
	ProductID uint   `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Location  string `json:"location"`
}

// InventoryUpdateInput represents the payload to update inventory quantity.
type InventoryUpdateInput struct {
	Quantity int `json:"quantity"`
}

// CycleCountSessionInput represents the payload to create a cycle count session.
type CycleCountSessionInput struct {
	SessionName string `json:"session_name"`
	CreatedBy   string `json:"created_by"`
	Notes       string `json:"notes"`
}

// CycleCountSessionUpdateInput represents the payload to update a session.
type CycleCountSessionUpdateInput struct {
	SessionName string `json:"session_name"`
	Status      string `json:"status"`
	Notes       string `json:"notes"`
}

// CycleCountItemInput represents the payload to create a cycle count item.
type CycleCountItemInput struct {
	SessionID   uint   `json:"session_id"`
	ProductID   uint   `json:"product_id"`
	ExpectedQty int    `json:"expected_qty"`
	Notes       string `json:"notes"`
}

// CycleCountItemUpdateInput represents the payload to update a cycle count item.
type CycleCountItemUpdateInput struct {
	CountedQty *int   `json:"counted_qty"`
	ScannedQty *int   `json:"scanned_qty"`
	Status     string `json:"status"`
	Notes      string `json:"notes"`
}

// ListInventory returns current inventory levels with pagination.
func (s *Service) ListInventory(ctx context.Context, pq pagination.Query) (pagination.Response, error) {
	items, total, err := s.inventory.List(ctx, pq)
	if err != nil {
		return pagination.Response{}, err
	}
	return pq.BuildResponse(items, total), nil
}

// GetInventoryByID returns a specific inventory record by ID.
func (s *Service) GetInventoryByID(ctx context.Context, id uint) (Inventory, error) {
	return s.inventory.GetByID(ctx, id)
}

// GetInventoryByBarcode returns a specific inventory record by barcode.
func (s *Service) GetInventoryByBarcode(ctx context.Context, barcode string) (Inventory, error) {
	if strings.TrimSpace(barcode) == "" {
		return Inventory{}, errors.New("barcode is required")
	}
	return s.inventory.GetByBarcode(ctx, barcode)
}

// CreateInventory validates and creates a new inventory record.
func (s *Service) CreateInventory(ctx context.Context, input InventoryInput) (Inventory, error) {
	if input.ProductID == 0 {
		return Inventory{}, errors.New("product_id is required")
	}
	if strings.TrimSpace(input.Location) == "" {
		return Inventory{}, errors.New("location is required")
	}

	record := Inventory{
		ProductID:   input.ProductID,
		Quantity:    input.Quantity,
		Location:    strings.TrimSpace(input.Location),
		LastCounted: time.Now(),
	}

	return s.inventory.Create(ctx, record)
}

// UpdateInventory validates and updates an existing inventory record.
func (s *Service) UpdateInventory(ctx context.Context, id uint, input InventoryUpdateInput) (Inventory, error) {
	existing, err := s.inventory.GetByID(ctx, id)
	if err != nil {
		return Inventory{}, err
	}

	existing.Quantity = input.Quantity
	existing.LastCounted = time.Now()

	return s.inventory.Update(ctx, existing)
}

// DeleteInventory removes an inventory record by ID.
func (s *Service) DeleteInventory(ctx context.Context, id uint) error {
	return s.inventory.Delete(ctx, id)
}

// UpsertInventory validates and persists an inventory record.
func (s *Service) UpsertInventory(ctx context.Context, input InventoryInput) (Inventory, error) {
	if input.ProductID == 0 {
		return Inventory{}, errors.New("product_id is required")
	}
	if strings.TrimSpace(input.Location) == "" {
		return Inventory{}, errors.New("location is required")
	}

	record := Inventory{
		ProductID:   input.ProductID,
		Quantity:    input.Quantity,
		Location:    strings.TrimSpace(input.Location),
		LastCounted: time.Now(),
	}

	return s.inventory.Upsert(ctx, record)
}

// ListSessions returns all cycle count sessions with pagination.
func (s *Service) ListSessions(ctx context.Context, pq pagination.Query) (pagination.Response, error) {
	items, total, err := s.cycleCounts.ListSessions(ctx, pq)
	if err != nil {
		return pagination.Response{}, err
	}
	return pq.BuildResponse(items, total), nil
}

// GetSessionByID returns a specific cycle count session by ID.
func (s *Service) GetSessionByID(ctx context.Context, id uint) (CycleCountSession, error) {
	return s.cycleCounts.GetSessionByID(ctx, id)
}

// CreateSession validates and persists a cycle count session.
func (s *Service) CreateSession(ctx context.Context, input CycleCountSessionInput) (CycleCountSession, error) {
	if strings.TrimSpace(input.SessionName) == "" {
		return CycleCountSession{}, errors.New("session_name is required")
	}

	session := CycleCountSession{
		SessionName: strings.TrimSpace(input.SessionName),
		Status:      "active",
		CreatedBy:   strings.TrimSpace(input.CreatedBy),
		Notes:       strings.TrimSpace(input.Notes),
		StartedAt:   time.Now(),
	}

	return s.cycleCounts.CreateSession(ctx, session)
}

// UpdateSession validates and updates an existing cycle count session.
func (s *Service) UpdateSession(ctx context.Context, id uint, input CycleCountSessionUpdateInput) (CycleCountSession, error) {
	existing, err := s.cycleCounts.GetSessionByID(ctx, id)
	if err != nil {
		return CycleCountSession{}, err
	}

	if strings.TrimSpace(input.SessionName) != "" {
		existing.SessionName = strings.TrimSpace(input.SessionName)
	}
	if strings.TrimSpace(input.Status) != "" {
		existing.Status = strings.TrimSpace(input.Status)
	}
	if strings.TrimSpace(input.Notes) != "" {
		existing.Notes = strings.TrimSpace(input.Notes)
	}

	return s.cycleCounts.UpdateSession(ctx, existing)
}

// DeleteSession removes a cycle count session by ID.
func (s *Service) DeleteSession(ctx context.Context, id uint) error {
	return s.cycleCounts.DeleteSession(ctx, id)
}

// CompleteSession marks a cycle count session as completed.
func (s *Service) CompleteSession(ctx context.Context, id uint) error {
	return s.cycleCounts.CompleteSession(ctx, id)
}

// ListItemsBySession returns all cycle count items for a specific session with pagination.
func (s *Service) ListItemsBySession(ctx context.Context, sessionID uint, pq pagination.Query) (pagination.Response, error) {
	items, total, err := s.cycleCounts.ListItemsBySession(ctx, sessionID, pq)
	if err != nil {
		return pagination.Response{}, err
	}
	return pq.BuildResponse(items, total), nil
}

// GetItemByID returns a specific cycle count item by ID.
func (s *Service) GetItemByID(ctx context.Context, id uint) (CycleCountItem, error) {
	return s.cycleCounts.GetItemByID(ctx, id)
}

// CreateItem validates and creates a new cycle count item.
func (s *Service) CreateItem(ctx context.Context, input CycleCountItemInput) (CycleCountItem, error) {
	if input.SessionID == 0 {
		return CycleCountItem{}, errors.New("session_id is required")
	}
	if input.ProductID == 0 {
		return CycleCountItem{}, errors.New("product_id is required")
	}

	item := CycleCountItem{
		SessionID:   input.SessionID,
		ProductID:   input.ProductID,
		ExpectedQty: input.ExpectedQty,
		Status:      "pending",
		Notes:       strings.TrimSpace(input.Notes),
	}

	return s.cycleCounts.CreateItem(ctx, item)
}

// UpdateItem validates and updates an existing cycle count item.
func (s *Service) UpdateItem(ctx context.Context, id uint, input CycleCountItemUpdateInput) (CycleCountItem, error) {
	existing, err := s.cycleCounts.GetItemByID(ctx, id)
	if err != nil {
		return CycleCountItem{}, err
	}

	if input.CountedQty != nil {
		existing.CountedQty = input.CountedQty
		variance := *input.CountedQty - existing.ExpectedQty
		existing.Variance = &variance
		now := time.Now()
		existing.CountedAt = &now
	}

	if input.ScannedQty != nil {
		existing.ScannedQty = *input.ScannedQty
	}

	if strings.TrimSpace(input.Status) != "" {
		existing.Status = strings.TrimSpace(input.Status)
	}

	if strings.TrimSpace(input.Notes) != "" {
		existing.Notes = strings.TrimSpace(input.Notes)
	}

	return s.cycleCounts.UpdateItem(ctx, existing)
}

// DeleteItem removes a cycle count item by ID.
func (s *Service) DeleteItem(ctx context.Context, id uint) error {
	return s.cycleCounts.DeleteItem(ctx, id)
}
