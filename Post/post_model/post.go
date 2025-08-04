package postmodel

import (
	"time"

	sharedmodel "github.com/bhawani027/User/model/shared_model"
)

type Post struct {
	ID       uint `gorm:"primarykey"`
	Content  string
	UserID   uint
	User     sharedmodel.UserBase `gorm:"foreignKey:UserID"`
	Comments []Comment
}

type Comment struct {
	ID        uint `gorm:"primarykey"`
	Content   string
	UserID    uint
	User      sharedmodel.UserBase
	Post      Post
	PostId    uint
	ParentID  *uint
	Replies   []Reply `gorm:"foreignKey:CommentID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Reply struct {
	ID        uint `gorm:"primaryKey"`
	Content   string
	CommentID uint
	CreatedAt time.Time
	UpdatedAt time.Time
}
