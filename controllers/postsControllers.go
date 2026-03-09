package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/naczea/go-crud/initializers"
	"github.com/naczea/go-crud/models"
)

func PostCreate(c *gin.Context) {

	var body struct {
		Body   string
		Tittle string
	}

	c.Bind(&body)

	post := models.Post{Tittle: body.Tittle, Body: body.Body}

	result := initializers.DB.Create(&post)

	if result.Error != nil {
		c.Status(400)
		return
	}

	c.JSON(200, gin.H{
		"message": post,
	})
}
