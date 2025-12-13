package warehouse

import "time"

// Inventory tracks stock by product and location.
type Inventory struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ProductID   uint      `gorm:"index;not null" json:"productId"`
	Barcode     string    `gorm:"size:100;index" json:"barcode"`
	Quantity    int       `gorm:"not null;default:0" json:"quantity"`
	Location    string    `gorm:"size:255" json:"location"`
	LastCounted time.Time `gorm:"autoUpdateTime" json:"lastCounted"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// TableName keeps Inventory aligned with the SQL schema.
func (Inventory) TableName() string {
	return "inventory"
}

// CycleCountSession groups a set of inventory counts.
type CycleCountSession struct {
	ID          uint             `gorm:"primaryKey" json:"id"`
	SessionName string           `gorm:"size:255" json:"sessionName"`
	Status      string           `gorm:"size:50;default:active" json:"status"`
	StartedAt   time.Time        `gorm:"autoCreateTime" json:"startedAt"`
	CompletedAt *time.Time       `json:"completedAt,omitempty"`
	CreatedBy   string           `gorm:"size:255" json:"createdBy"`
	Notes       string           `gorm:"type:text" json:"notes"`
	Items       []CycleCountItem `gorm:"foreignKey:SessionID" json:"items,omitempty"`
}

// TableName matches the SQL schema.
func (CycleCountSession) TableName() string {
	return "cycle_count_sessions"
}

// CycleCountItem tracks counts for a product within a session.
type CycleCountItem struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	SessionID   uint       `gorm:"index;not null" json:"sessionId"`
	ProductID   uint       `gorm:"index;not null" json:"productId"`
	ExpectedQty int        `gorm:"not null;default:0" json:"expectedQty"`
	CountedQty  *int       `json:"countedQty,omitempty"`
	Variance    *int       `json:"variance,omitempty"`
	Status      string     `gorm:"size:50;default:pending" json:"status"`
	ScannedQty  int        `gorm:"default:0" json:"scannedQty"`
	CountedAt   *time.Time `json:"countedAt,omitempty"`
	Notes       string     `gorm:"type:text" json:"notes"`
}

// TableName matches the SQL schema.
func (CycleCountItem) TableName() string {
	return "cycle_count_items"
}
