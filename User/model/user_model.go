package model

import (
	"time"

	postmodel "github.com/bhawani027/Post/post_model"
)

type User struct {
	ID        uint      `json:"id"`
	Firstname string    `json:"firstname"`
	Lastname  string    `json:"lastname"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json: "updated_at"`
	Posts     []postmodel.Post
	Comments  []postmodel.Comment
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
