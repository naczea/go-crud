package main

import (
	"github.com/naczea/go-crud/initializers"
	"github.com/naczea/go-crud/models"
)

func init() {
	initializers.LoadVariables()
	initializers.ConnectDB()
}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})
}
