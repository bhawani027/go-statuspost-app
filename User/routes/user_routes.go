package routes

import (
	posthandler "github.com/bhawani027/Post/handler"
	postservices "github.com/bhawani027/Post/services"
	"github.com/bhawani027/User/handler"
	"github.com/bhawani027/User/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoute(r *gin.Engine, postService *postservices.PostService) {
	api := r.Group("/api")

	// Public routes
	api.POST("/register", handler.RegisterUser)
	api.POST("/login", handler.Login)

	// Protected routes
	protected := api.Group("/")
	protected.Use(middleware.Authmiddleware())

	postHandler := posthandler.NewpostHandler(postService)
	{
		protected.POST("/post", postHandler.CreatePost)
		protected.POST("/add-comment", postHandler.AddComment)
		protected.GET("/posts", postHandler.GetPosts)
	}
}
