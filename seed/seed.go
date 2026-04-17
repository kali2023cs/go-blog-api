package seed

import (
	"go-blog-api/config"
	"go-blog-api/models"
	"fmt"
	"log"
)

func SeedDatabase() {
	// 1. Create Users
	users := []models.User{
		{Name: "John Doe", Email: "john@example.com"},
		{Name: "Jane Smith", Email: "jane@example.com"},
	}

	for i := range users {
		if err := config.DB.FirstOrCreate(&users[i], models.User{Email: users[i].Email}).Error; err != nil {
			log.Printf("Could not seed user %s: %v", users[i].Name, err)
		}
	}

	// 2. Create Tags
	tags := []models.Tag{
		{Name: "Golang"},
		{Name: "Database"},
		{Name: "Gin"},
		{Name: "GORM"},
		{Name: "MySQL"},
	}

	for i := range tags {
		if err := config.DB.FirstOrCreate(&tags[i], models.Tag{Name: tags[i].Name}).Error; err != nil {
			log.Printf("Could not seed tag %s: %v", tags[i].Name, err)
		}
	}

	// 3. Create Posts
	posts := []models.Post{
		{
			Title:   "Mastering GORM Relationships",
			Slug:    "mastering-gorm-relationships",
			Content: "GORM makes handling one-to-many and many-to-many relationships easy.",
			UserID:  users[0].ID,
			Tags:    []models.Tag{tags[0], tags[1], tags[3]},
		},
		{
			Title:   "Understanding N+1 Problem",
			Slug:    "understanding-n-plus-1",
			Content: "The N+1 problem occurs when you fetch records in a loop instead of using Preload.",
			UserID:  users[1].ID,
			Tags:    []models.Tag{tags[1], tags[4]},
		},
		{
			Title:   "Building Fast APIs with Gin",
			Slug:    "building-fast-apis-gin",
			Content: "Gin is a high-performance HTTP web framework written in Golang.",
			UserID:  users[0].ID,
			Tags:    []models.Tag{tags[0], tags[2]},
		},
	}

	for i := range posts {
		// Check if post exists by slug to avoid duplicates
		var existingPost models.Post
		if err := config.DB.Where("slug = ?", posts[i].Slug).First(&existingPost).Error; err != nil {
			// Not found, create it
			if err := config.DB.Create(&posts[i]).Error; err != nil {
				log.Printf("Could not seed post %s: %v", posts[i].Title, err)
			}
		}
	}

	fmt.Println("Database seeding completed!")
}
