package postservices

import (
	postmodel "github.com/bhawani027/Post/post_model"
	postrepository "github.com/bhawani027/Post/repository"
)

type PostService struct {
	Repo *postrepository.Postrepository
}

func NewPostService(repo *postrepository.Postrepository) *PostService {
	return &PostService{Repo: repo}
}

func (s *PostService) CreatePost(post *postmodel.Post) error {
	return s.Repo.CreatePost(post)
}

func (s *PostService) GetPosts() ([]postmodel.Post, error) {
	return s.Repo.GetAllPostwithComments()
}

func (s *PostService) AddComment(comment *postmodel.Comment) error {
	return s.Repo.AddComment(comment)
}
