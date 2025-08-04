package postrepository

import (
	postmodel "github.com/bhawani027/Post/post_model"
	"gorm.io/gorm"
)

type Postrepository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) *Postrepository {
	return &Postrepository{DB: db}
}

func (r *Postrepository) CreatePost(post *postmodel.Post) error {
	return r.DB.Create(post).Error
}

func (r *Postrepository) GetAllPostwithComments() ([]postmodel.Post, error) {
	var posts []postmodel.Post
	err := r.DB.
		Preload("User").
		Preload("Comments", func(db *gorm.DB) *gorm.DB {
			return db.Where("parent_id IS NULL")
		}).
		Preload("Comments.Replies").
		Preload("Comments.User").
		Preload("Comments.Replies.User").
		Find(&posts).Error
	return posts, err
}

func (r *Postrepository) AddComment(comment *postmodel.Comment) error {
	return r.DB.Create(comment).Error
}
