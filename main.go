package main

import (
	postmodel "github.com/bhawani027/Post/post_model"
	postrepository "github.com/bhawani027/Post/repository"
	postservices "github.com/bhawani027/Post/services"
	"github.com/bhawani027/User/routes"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"

	"log"

	"gorm.io/gorm"
)

func main() {
	// Initialize DB (you can change sqlite to postgres or mysql as needed)
	db, err := gorm.Open(sqlite.Open("post.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}
	err = db.AutoMigrate(
		&postmodel.Post{},
		&postmodel.Comment{},
		&postmodel.Reply{},
	)
	if err != nil {
		log.Fatal("AutoMigrate failed:", err)
	}

	// Create repository and service
	postRepo := postrepository.NewRepository(db)
	postService := postservices.NewPostService(postRepo)

	// Setup routes
	r := gin.Default()
	routes.RegisterRoute(r, postService)

	// Run server
	r.Run(":8000")
}
