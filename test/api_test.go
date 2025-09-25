package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/product-go-mongodb-api/controllers"
	"github.com/product-go-mongodb-api/database"
	"github.com/product-go-mongodb-api/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter() (*gin.Engine, *database.MongoDB) {
	// Usar banco de dados de teste
	db, err := database.NewMongoDB("mongodb://localhost:27017", "product_api_test")
	if err != nil {
		// Em caso de erro, retornar um router vazio e nil para o banco de dados
		router := gin.Default()
		return router, nil
	}

	// Limpar coleções para testes
	db.Products.Drop(nil)
	db.Categories.Drop(nil)
	db.Posts.Drop(nil)

	// Configurar controladores
	productController := controllers.NewProductController(db)
	categoryController := controllers.NewCategoryController(db)
	postController := controllers.NewPostController(db)
	uploadController := controllers.NewUploadController("./test_uploads")

	// Configurar router
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	// Rotas de produtos
	products := router.Group("/api/products")
	{
		products.POST("", productController.CreateProduct)
		products.GET("", productController.ListProducts)
		products.GET("/:id", productController.GetProduct)
		products.PUT("/:id", productController.UpdateProduct)
		products.DELETE("/:id", productController.DeleteProduct)
	}

	// Rotas de categorias
	categories := router.Group("/api/categories")
	{
		categories.POST("", categoryController.CreateCategory)
		categories.GET("", categoryController.ListCategories)
		categories.GET("/:id", categoryController.GetCategory)
		categories.PUT("/:id", categoryController.UpdateCategory)
		categories.DELETE("/:id", categoryController.DeleteCategory)
	}

	// Rotas de posts
	posts := router.Group("/api/posts")
	{
		posts.POST("", postController.CreatePost)
		posts.GET("", postController.ListPosts)
		posts.GET("/search", postController.SearchPosts)
		posts.GET("/:id", postController.GetPost)
		posts.PUT("/:id", postController.UpdatePost)
		posts.DELETE("/:id", postController.DeletePost)
	}

	// Rota de upload
	router.POST("/api/upload", uploadController.UploadImage)

	return router, db
}

func TestCategoryAPI(t *testing.T) {
	router, db := setupRouter()
	if db == nil {
		t.Skip("Não foi possível conectar ao MongoDB")
		return
	}
	defer db.Close()

	// Test category creation
	categoryInput := models.CategoryInput{
		Name: "Electronics",
	}
	categoryJSON, _ := json.Marshal(categoryInput)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/categories", bytes.NewBuffer(categoryJSON))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var category models.Category
	err := json.Unmarshal(w.Body.Bytes(), &category)
	assert.NoError(t, err)
	assert.Equal(t, "Electronics", category.Name)
	assert.NotEmpty(t, category.ID)

	// Test category listing
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/categories", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var categories []models.Category
	err = json.Unmarshal(w.Body.Bytes(), &categories)
	assert.NoError(t, err)
	assert.Len(t, categories, 1)
}

func TestProductAPI(t *testing.T) {
	router, db := setupRouter()
	if db == nil {
		t.Skip("Não foi possível conectar ao MongoDB")
		return
	}
	defer db.Close()

	// Criar categoria primeiro
	categoryInput := models.CategoryInput{
		Name: "Electronics",
	}
	categoryJSON, _ := json.Marshal(categoryInput)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/categories", bytes.NewBuffer(categoryJSON))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	var category models.Category
	json.Unmarshal(w.Body.Bytes(), &category)

	// Test product creation
	productInput := models.ProductInput{
		Name:        "Smartphone XYZ",
		Description: "Latest generation smartphone",
		Price:       1999.99,
		Quantity:    10,
		CategoryID:  category.ID.Hex(),
	}
	productJSON, _ := json.Marshal(productInput)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/products", bytes.NewBuffer(productJSON))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var product models.Product
	err := json.Unmarshal(w.Body.Bytes(), &product)
	assert.NoError(t, err)
	assert.Equal(t, "Smartphone XYZ", product.Name)
	assert.Equal(t, 1999.99, product.Price)
	assert.Equal(t, category.ID, product.CategoryID)

	// Test product listing
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/products", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var products []models.Product
	err = json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	assert.Len(t, products, 1)

	// Test filtering by category
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", fmt.Sprintf("/api/products?category_id=%s", category.ID.Hex()), nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	assert.Len(t, products, 1)
}

func TestPostAPI(t *testing.T) {
	router, db := setupRouter()
	if db == nil {
		t.Skip("Não foi possível conectar ao MongoDB")
		return
	}
	defer db.Close()

	// Test creating a post with Markdown
	postInput := models.PostInput{
		Title:   "New products coming",
		Content: "# Big news\n\nNew **products** coming soon!",
		Tags:    []string{"news", "products"},
	}
	postJSON, _ := json.Marshal(postInput)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/posts", bytes.NewBuffer(postJSON))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var post models.Post
	err := json.Unmarshal(w.Body.Bytes(), &post)
	assert.NoError(t, err)
	assert.Equal(t, "New products coming", post.Title)
	assert.Contains(t, post.ContentHTML, "<h1>Big news</h1>")
	assert.Contains(t, post.ContentHTML, "<strong>products</strong>")
	assert.Len(t, post.Tags, 2)

	// Test search by tag
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/posts?tag=news", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var posts []models.Post
	err = json.Unmarshal(w.Body.Bytes(), &posts)
	assert.NoError(t, err)
	assert.Len(t, posts, 1)

	// Test search by title
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/posts/search?q=products", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &posts)
	assert.NoError(t, err)
	assert.Len(t, posts, 1)
}