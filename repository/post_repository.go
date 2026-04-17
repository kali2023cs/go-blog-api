package repository

import (
	"go-blog-api/config"
	"go-blog-api/models"
)

// GetAllPostsEager demonstrates EAGER LOADING
// It fetches all posts along with their authors and tags in just a few queries (Preload)
// This avoids the N+1 problem.
func GetAllPostsEager() ([]models.Post, error) {
	var posts []models.Post
	// Preload handles relationships efficiently using "IN" clauses
	// Queries: 1 (Posts) + 1 (Users) + 1 (Pivot) + 1 (Tags) = 4 queries total
	err := config.DB.Preload("Author").Preload("Tags").Find(&posts).Error
	return posts, err
}

// GetAllPostsLazy demonstrates LAZY LOADING simulation (N+1 Problem)
// It fetches posts first, then iterates through each post to fetch its author and tags individually.
// This is intentionally inefficient to show the performance impact.
func GetAllPostsLazy() ([]models.Post, error) {
	var posts []models.Post
	
	// 1st Query: SELECT * FROM posts;
	if err := config.DB.Find(&posts).Error; err != nil {
		return nil, err
	}

	for i := range posts {
		// N Queries for Authors: SELECT * FROM users WHERE id = ?;
		config.DB.Model(&posts[i]).Association("Author").Find(&posts[i].Author)
		
		// N Queries for Tags: SELECT * FROM tags JOIN post_tags ... WHERE post_id = ?;
		config.DB.Model(&posts[i]).Association("Tags").Find(&posts[i].Tags)
	}

	// Total Queries: 1 + 2*N (where N is number of posts)
	return posts, nil
}
