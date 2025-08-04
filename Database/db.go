package database

import (
	"log"

	postmodel "github.com/bhawani027/Post/post_model"
	"github.com/bhawani027/User/model"
	"github.com/glebarez/sqlite"

	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	var err error
	database, err := gorm.Open(sqlite.Open("posts.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = database.AutoMigrate(
		&model.User{},
		&postmodel.Post{},
		&postmodel.Comment{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate models: %v", err)
	}

	DB = database
}
