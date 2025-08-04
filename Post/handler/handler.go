package posthandler

import (
	"net/http"

	postmodel "github.com/bhawani027/Post/post_model"
	postservices "github.com/bhawani027/Post/services"
	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	Service *postservices.PostService
}

func NewpostHandler(service *postservices.PostService) *PostHandler {
	return &PostHandler{Service: service}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	var input struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("userID").(uint)

	post := postmodel.Post{
		Content: input.Content,
		UserID:  userID,
	}
	if err := h.Service.CreatePost(&post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, post)
}

func (h *PostHandler) AddComment(c *gin.Context) {
	var input struct {
		PostID   uint   `json:"post_id" binding:"required"`
		Content  string `json:"content" binding:"required"`
		ParentID *uint  `json:"parent_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("userID").(uint)

	comment := postmodel.Comment{
		PostId:   input.PostID,
		Content:  input.Content,
		UserID:   userID,
		ParentID: input.ParentID,
	}
	if err := h.Service.AddComment(&comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, comment)
}

func (h *PostHandler) GetPosts(c *gin.Context) {
	posts, err := h.Service.GetPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, posts)
}
