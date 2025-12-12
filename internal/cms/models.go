package cms

import "time"

// Category represents a CMS category.
type Category struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	Name        string            `gorm:"size:255;not null;index:,unique" json:"name"`
	Description string            `gorm:"type:text" json:"description"`
	Products    []ProductCategory `gorm:"foreignKey:CategoryID" json:"-"`
}

// Label represents a CMS label or tag.
type Label struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:255;not null;index:,unique" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Products    []ProductLabel `gorm:"foreignKey:LabelID" json:"-"`
}

// Product captures CMS product metadata.
type Product struct {
	ID                uint                   `gorm:"primaryKey" json:"id"`
	Name              string                 `gorm:"size:255;not null;uniqueIndex" json:"name"`
	Slug              string                 `gorm:"size:255;index" json:"slug"`
	Description       string                 `gorm:"type:text" json:"description"`
	ShortDescription  string                 `gorm:"type:text" json:"shortDescription"`
	Price             float64                `gorm:"type:real" json:"price"`
	Currency          string                 `gorm:"size:8" json:"currency"`
	InStock           bool                   `gorm:"default:false" json:"inStock"`
	Featured          bool                   `gorm:"default:false" json:"featured"`
	Image             string                 `gorm:"size:1024" json:"image"`
	Barcode           string                 `gorm:"size:255" json:"barcode"`
	SKU               string                 `gorm:"size:128" json:"sku"`
	Categories        []Category             `gorm:"many2many:product_categories;constraint:OnDelete:CASCADE;" json:"categories,omitempty"`
	Labels            []Label                `gorm:"many2many:product_labels;constraint:OnDelete:CASCADE;" json:"labels,omitempty"`
	Pictures          []ProductPicture       `gorm:"constraint:OnDelete:CASCADE;" json:"pictures,omitempty"`
	Features          []ProductFeature       `gorm:"constraint:OnDelete:CASCADE;" json:"features,omitempty"`
	Specifications    []ProductSpecification `gorm:"constraint:OnDelete:CASCADE;" json:"specifications,omitempty"`
	TechnicalSpecs    []ProductTechnicalSpec `gorm:"constraint:OnDelete:CASCADE;" json:"technicalSpecs,omitempty"`
	SEOKeywords       []ProductSEOKeyword    `gorm:"constraint:OnDelete:CASCADE;" json:"seoKeywords,omitempty"`
	RelatedProducts   []Product              `gorm:"many2many:product_related;joinForeignKey:ProductID;joinReferences:RelatedProductID" json:"relatedProducts,omitempty"`
	RelatedToProducts []Product              `gorm:"many2many:product_related;joinForeignKey:RelatedProductID;joinReferences:ProductID" json:"-"`
}

// ProductCategory maps products to categories.
type ProductCategory struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	ProductID  uint `gorm:"index" json:"product_id"`
	CategoryID uint `gorm:"index" json:"category_id"`
}

// TableName ensures ProductCategory matches the SQL schema.
func (ProductCategory) TableName() string {
	return "product_categories"
}

// ProductLabel maps products to labels.
type ProductLabel struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	ProductID uint `gorm:"index" json:"product_id"`
	LabelID   uint `gorm:"index" json:"label_id"`
}

// TableName ensures ProductLabel matches the SQL schema.
func (ProductLabel) TableName() string {
	return "product_labels"
}

// ProductPicture stores image references for products.
type ProductPicture struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	ProductID    uint   `gorm:"index" json:"product_id"`
	ImageURL     string `gorm:"size:1024" json:"image_url"`
	DisplayOrder int    `gorm:"default:0" json:"display_order"`
}

// TableName matches the existing schema.
func (ProductPicture) TableName() string {
	return "product_pictures"
}

// ProductFeature stores marketing-friendly product features.
type ProductFeature struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ProductID    uint      `gorm:"index" json:"product_id"`
	FeatureText  string    `gorm:"type:text;not null" json:"feature_text"`
	DisplayOrder int       `gorm:"default:0" json:"display_order"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName matches the existing schema.
func (ProductFeature) TableName() string {
	return "product_features"
}

// ProductSpecification stores product specifications.
type ProductSpecification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProductID uint      `gorm:"index" json:"product_id"`
	SpecName  string    `gorm:"size:255;not null" json:"spec_name"`
	SpecValue string    `gorm:"type:text;not null" json:"spec_value"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName matches the existing schema.
func (ProductSpecification) TableName() string {
	return "product_specifications"
}

// ProductTechnicalSpec stores technical specs separate from marketing specs.
type ProductTechnicalSpec struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProductID uint      `gorm:"index" json:"product_id"`
	SpecName  string    `gorm:"size:255;not null" json:"spec_name"`
	SpecValue string    `gorm:"type:text;not null" json:"spec_value"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName matches the existing schema.
func (ProductTechnicalSpec) TableName() string {
	return "product_technical_specs"
}

// ProductSEOKeyword stores SEO keywords for a product.
type ProductSEOKeyword struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProductID uint      `gorm:"index" json:"product_id"`
	Keyword   string    `gorm:"size:255;not null" json:"keyword"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName matches the existing schema.
func (ProductSEOKeyword) TableName() string {
	return "product_seo_keywords"
}

// ProductRelation represents related products.
type ProductRelation struct {
	ProductID        uint      `gorm:"primaryKey" json:"product_id"`
	RelatedProductID uint      `gorm:"primaryKey" json:"related_product_id"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName matches the existing schema.
func (ProductRelation) TableName() string {
	return "product_related"
}
