package pagination

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// Query holds pagination and sorting parameters from Vuetify data tables.
type Query struct {
	Page         int
	ItemsPerPage int
	SortBy       string
	SortOrder    string
	Search       string
}

// Response wraps paginated results with metadata.
type Response struct {
	Items        interface{} `json:"items"`
	Total        int64       `json:"total"`
	Page         int         `json:"page"`
	ItemsPerPage int         `json:"itemsPerPage"`
	PageCount    int         `json:"pageCount"`
}

// Parse extracts pagination parameters from Fiber context query string.
// Validates and sanitizes all inputs to prevent injection attacks.
func Parse(c *fiber.Ctx) Query {
	q := Query{
		Page:         parsePositiveInt(c.Query("page", "1"), 1),
		ItemsPerPage: parsePositiveInt(c.Query("itemsPerPage", "10"), 10),
		SortBy:       sanitizeSortBy(c.Query("sortBy", "")),
		SortOrder:    sanitizeSortOrder(c.Query("sortOrder", "asc")),
		Search:       c.Query("search", ""),
	}

	// Limit max items per page to prevent resource exhaustion
	if q.ItemsPerPage > 100 {
		q.ItemsPerPage = 100
	}

	// Ensure page is at least 1
	if q.Page < 1 {
		q.Page = 1
	}

	return q
}

// Apply applies pagination and sorting to a GORM query.
// Uses parameterized queries to prevent SQL injection.
func (q Query) Apply(db *gorm.DB) *gorm.DB {
	offset := (q.Page - 1) * q.ItemsPerPage

	db = db.Offset(offset).Limit(q.ItemsPerPage)

	// Apply sorting if specified
	if q.SortBy != "" {
		order := q.SortBy + " " + q.SortOrder
		db = db.Order(order)
	}

	return db
}

// BuildResponse creates a paginated response with metadata.
func (q Query) BuildResponse(items interface{}, total int64) Response {
	pageCount := int((total + int64(q.ItemsPerPage) - 1) / int64(q.ItemsPerPage))
	if pageCount < 1 {
		pageCount = 1
	}

	return Response{
		Items:        items,
		Total:        total,
		Page:         q.Page,
		ItemsPerPage: q.ItemsPerPage,
		PageCount:    pageCount,
	}
}

// parsePositiveInt parses a string to positive integer with fallback.
func parsePositiveInt(s string, fallback int) int {
	val, err := strconv.Atoi(s)
	if err != nil || val < 1 {
		return fallback
	}
	return val
}

// sanitizeSortBy validates column name to prevent SQL injection.
// Only allows alphanumeric characters, underscores, and dots (for joins).
func sanitizeSortBy(s string) string {
	if s == "" {
		return ""
	}

	// Remove any characters that aren't alphanumeric, underscore, or dot
	var cleaned strings.Builder
	for _, ch := range s {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '_' || ch == '.' {
			cleaned.WriteRune(ch)
		}
	}

	return cleaned.String()
}

// sanitizeSortOrder ensures only 'asc' or 'desc' is allowed.
func sanitizeSortOrder(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "desc" {
		return "desc"
	}
	return "asc"
}
