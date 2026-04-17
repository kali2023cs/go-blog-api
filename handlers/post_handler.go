package handlers

import (
	"go-blog-api/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetPostsEfficient handles GET /posts/efficient
func GetPostsEfficient(c *gin.Context) {
	posts, err := repository.GetAllPostsEager()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts efficiently"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Fetched posts using Eager Loading (Preload)",
		"count":   len(posts),
		"data":    posts,
	})
}

// GetPostsInefficient handles GET /posts/inefficient
func GetPostsInefficient(c *gin.Context) {
	posts, err := repository.GetAllPostsLazy()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts inefficiently"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Fetched posts using Lazy Loading simulation (N+1 Problem)",
		"count":   len(posts),
		"data":    posts,
	})
}
