package warehouse

import (
	"context"
	"errors"
	"strings"
	"time"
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

// CycleCountSessionInput represents the payload to create a cycle count session.
type CycleCountSessionInput struct {
	SessionName string `json:"session_name"`
	CreatedBy   string `json:"created_by"`
	Notes       string `json:"notes"`
}

// ListInventory returns current inventory levels.
func (s *Service) ListInventory(ctx context.Context) ([]Inventory, error) {
	return s.inventory.List(ctx)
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

// ListSessions returns all cycle count sessions.
func (s *Service) ListSessions(ctx context.Context) ([]CycleCountSession, error) {
	return s.cycleCounts.ListSessions(ctx)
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
