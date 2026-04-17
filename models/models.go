package models

import (
	"time"

	"gorm.io/gorm"
)

// User model - Demonstrates One-to-Many with Post
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	Email     string         `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Posts     []Post         `gorm:"foreignKey:UserID" json:"posts,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Post model - Demonstrates N:1 with User, N:M with Tag, and Indexing Strategies
type Post struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"size:255;not null" json:"title"`
	Slug      string         `gorm:"size:255;uniqueIndex;not null" json:"slug"` // Indexing: Unique Index for fast lookup
	Content   string         `gorm:"type:text;not null" json:"content"`
	UserID    uint           `gorm:"index" json:"user_id"` // Indexing: Foreign Key Index
	Author    User           `gorm:"foreignKey:UserID" json:"author,omitempty"`
	Tags      []Tag          `gorm:"many2many:post_tags;" json:"tags,omitempty"` // Many-to-Many Relationship
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Tag model - Demonstrates Many-to-Many with Post
type Tag struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:50;uniqueIndex;not null" json:"name"` // Indexing: Unique Index
	Posts     []Post         `gorm:"many2many:post_tags;" json:"posts,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
