package main

import (
	"github.com/gin-gonic/gin"
	"github.com/naczea/go-crud/controllers"
	"github.com/naczea/go-crud/initializers"
)

func init() {
	initializers.LoadVariables()
	initializers.ConnectDB()
}

func main() {
	router := gin.Default()
	router.POST("/posts", controllers.PostCreate)
	router.Run()
}
