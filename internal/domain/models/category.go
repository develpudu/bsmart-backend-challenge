package models

import (
	"time"

	"gorm.io/gorm"
)

// Category represents a product category in the system
type Category struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"not null;size:255;uniqueIndex;index" validate:"required,min=1,max=255"`
	Description string    `json:"description" gorm:"type:text"`
	Products    []Product `json:"products,omitempty" gorm:"many2many:product_categories;"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name for the Category model
func (Category) TableName() string {
	return "categories"
}

// BeforeDelete hook to check if category has associated products
func (c *Category) BeforeDelete(tx *gorm.DB) error {
	var count int64
	if err := tx.Model(&Product{}).Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ?", c.ID).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return gorm.ErrRecordNotFound // This will be handled as a business logic error
	}

	return nil
}