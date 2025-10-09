package models

// GetAllModels returns all models for database migration
func GetAllModels() []interface{} {
	return []interface{}{
		&User{},
		&Category{},
		&Product{},
		&ProductHistory{},
	}
}