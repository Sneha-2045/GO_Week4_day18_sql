package controllers

import (
	"net/http"

	"blog-api/config"
	"blog-api/models"

	"github.com/gin-gonic/gin"
)

func CreateBlog(c *gin.Context) {

	var blog models.Blog

	if err := c.ShouldBindJSON(&blog); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := config.DB.Create(&blog).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create blog",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Blog Created Successfully",
		"blog":    blog,
	})
}