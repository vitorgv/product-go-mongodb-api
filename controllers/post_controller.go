package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/product-go-mongodb-api/database"
	"github.com/product-go-mongodb-api/models"
	"github.com/gin-gonic/gin"
	"github.com/russross/blackfriday/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PostController manages post operations
type PostController struct {
	DB *database.MongoDB
}

// NewPostController creates a new post controller
func NewPostController(db *database.MongoDB) *PostController {
	return &PostController{DB: db}
}

// CreatePost creates a new post
func (pc *PostController) CreatePost(c *gin.Context) {
	var input models.PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Processar o conteúdo Markdown para HTML
	htmlContent := string(blackfriday.Run([]byte(input.Content)))

	// Criar o post
	now := time.Now()
	post := models.Post{
		ID:          primitive.NewObjectID(),
		Title:       input.Title,
		Content:     input.Content,
		ContentHTML: htmlContent,
		Tags:        input.Tags,
		ImageURL:    input.ImageURL,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := pc.DB.Posts.InsertOne(ctx, post)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar post"})
		return
	}

	c.JSON(http.StatusCreated, post)
}

// GetPost busca um post pelo ID
func (pc *PostController) GetPost(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var post models.Post
	err = pc.DB.Posts.FindOne(ctx, bson.M{"_id": objectID}).Decode(&post)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	c.JSON(http.StatusOK, post)
}

// UpdatePost atualiza um post existente
func (pc *PostController) UpdatePost(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var input models.PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Processar o conteúdo Markdown para HTML
	htmlContent := string(blackfriday.Run([]byte(input.Content)))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"title":        input.Title,
			"content":      input.Content,
			"html_content": htmlContent,
			"tags":         input.Tags,
			"image_url":    input.ImageURL,
			"updated_at":   time.Now(),
		},
	}

	result, err := pc.DB.Posts.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar post"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	// Buscar o post atualizado
	var updatedPost models.Post
	err = pc.DB.Posts.FindOne(ctx, bson.M{"_id": objectID}).Decode(&updatedPost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar post atualizado"})
		return
	}

	c.JSON(http.StatusOK, updatedPost)
}

// DeletePost remove um post
func (pc *PostController) DeletePost(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := pc.DB.Posts.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao excluir post"})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post não encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post excluído com sucesso"})
}

// ListPosts lista todos os posts com opção de filtro por tags e título
func (pc *PostController) ListPosts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Filtros
	filter := bson.M{}
	
	// Filtro por tags
	if tag := c.Query("tag"); tag != "" {
		filter["tags"] = bson.M{"$in": []string{tag}}
	}
	
	// Filtro por título
	if title := c.Query("title"); title != "" {
		filter["title"] = bson.M{"$regex": primitive.Regex{Pattern: title, Options: "i"}}
	}

	cursor, err := pc.DB.Posts.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar posts"})
		return
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	if err := cursor.All(ctx, &posts); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao decodificar posts"})
		return
	}

	c.JSON(http.StatusOK, posts)
}

// SearchPosts busca posts por tags e/ou título
func (pc *PostController) SearchPosts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parâmetro de busca 'q' é obrigatório"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Buscar por título ou tags
	filter := bson.M{
		"$or": []bson.M{
			{"title": bson.M{"$regex": primitive.Regex{Pattern: query, Options: "i"}}},
			{"tags": bson.M{"$in": []string{query}}},
		},
	}

	cursor, err := pc.DB.Posts.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar posts"})
		return
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	if err := cursor.All(ctx, &posts); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao decodificar posts"})
		return
	}

	c.JSON(http.StatusOK, posts)
}