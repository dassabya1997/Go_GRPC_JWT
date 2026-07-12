package db

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// VolumeModel maps to a row in the "volumes" database table.
// The `gorm:"..."` tags tell GORM how to map fields to columns.
type VolumeModel struct {
	gorm.Model         // adds: ID (uint), CreatedAt, UpdatedAt, DeletedAt
	VolumeID  string   `gorm:"uniqueIndex"`
	Name      string
	SizeGB    int32
	Status    string
}

// Connect opens (or creates) volumes.db in the current directory
func Connect() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("volumes.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// AutoMigrate creates/updates the table to match the struct
	db.AutoMigrate(&VolumeModel{})
	return db, nil
}