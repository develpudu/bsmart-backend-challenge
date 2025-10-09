package models

import (
	"time"

	"gorm.io/gorm"
)

// Product represents a product in the system
type Product struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Name        string     `json:"name" gorm:"not null;size:255;index" validate:"required,min=1,max=255"`
	Description string     `json:"description" gorm:"type:text"`
	Price       float64    `json:"price" gorm:"not null;check:price >= 0;index" validate:"required,min=0"`
	Stock       int        `json:"stock" gorm:"not null;check:stock >= 0;index" validate:"required,min=0"`
	Categories  []Category `json:"categories" gorm:"many2many:product_categories;"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name for the Product model
func (Product) TableName() string {
	return "products"
}

// BeforeUpdate hook to track price and stock changes
func (p *Product) BeforeUpdate(tx *gorm.DB) error {
	// Get the original product to compare changes
	var original Product
	if err := tx.First(&original, p.ID).Error; err != nil {
		return err
	}

	// If price or stock changed, create history record
	if original.Price != p.Price || original.Stock != p.Stock {
		history := ProductHistory{
			ProductID: p.ID,
			Price:     original.Price,
			Stock:     original.Stock,
			ChangedAt: time.Now().UTC(),
		}
		
		if err := tx.Create(&history).Error; err != nil {
			return err
		}
	}

	return nil
}

// ProductHistory represents the history of price and stock changes for a product
type ProductHistory struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ProductID uint      `json:"product_id" gorm:"not null;index"`
	Product   Product   `json:"product" gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE"`
	Price     float64   `json:"price" gorm:"not null"`
	Stock     int       `json:"stock" gorm:"not null"`
	ChangedAt time.Time `json:"changed_at" gorm:"not null;index"`
}

// TableName returns the table name for the ProductHistory model
func (ProductHistory) TableName() string {
	return "product_histories"
}