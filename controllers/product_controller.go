package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/product-go-mongodb-api/database"
	"github.com/product-go-mongodb-api/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ProductController manages product operations
type ProductController struct {
	DB *database.MongoDB
}

// NewProductController cria um novo controlador de produtos
func NewProductController(db *database.MongoDB) *ProductController {
	return &ProductController{DB: db}
}

// CreateProduct cria um novo produto
func (pc *ProductController) CreateProduct(c *gin.Context) {
	var input models.ProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Converter CategoryID de string para ObjectID
	categoryID, err := primitive.ObjectIDFromHex(input.CategoryID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de categoria inválido"})
		return
	}

	// Criar o produto
	now := time.Now()
	product := models.Product{
		ID:          primitive.NewObjectID(),
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Quantity:    input.Quantity,
		CategoryID:  categoryID,
		ImageURL:    input.ImageURL,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = pc.DB.Products.InsertOne(ctx, product)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar produto"})
		return
	}

	c.JSON(http.StatusCreated, product)
}

// GetProduct busca um produto pelo ID
func (pc *ProductController) GetProduct(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var product models.Product
	err = pc.DB.Products.FindOne(ctx, bson.M{"_id": objectID}).Decode(&product)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// UpdateProduct atualiza um produto existente
func (pc *ProductController) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var input models.ProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Converter CategoryID de string para ObjectID
	categoryID, err := primitive.ObjectIDFromHex(input.CategoryID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de categoria inválido"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"name":        input.Name,
			"description": input.Description,
			"price":       input.Price,
			"quantity":    input.Quantity,
			"category_id": categoryID,
			"image_url":   input.ImageURL,
			"updated_at":  time.Now(),
		},
	}

	result, err := pc.DB.Products.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar produto"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// Buscar o produto atualizado
	var updatedProduct models.Product
	err = pc.DB.Products.FindOne(ctx, bson.M{"_id": objectID}).Decode(&updatedProduct)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar produto atualizado"})
		return
	}

	c.JSON(http.StatusOK, updatedProduct)
}

// DeleteProduct remove um produto
func (pc *ProductController) DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := pc.DB.Products.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao excluir produto"})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produto não encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Produto excluído com sucesso"})
}

// ListProducts lista todos os produtos com filtros opcionais
func (pc *ProductController) ListProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Filtros
	filter := bson.M{}

	// Filtro por categoria
	categoryID := c.Query("category_id")
	if categoryID != "" {
		objID, err := primitive.ObjectIDFromHex(categoryID)
		if err == nil {
			filter["category_id"] = objID
		}
	}

	// Busca por nome
	name := c.Query("name")
	if name != "" {
		filter["name"] = bson.M{"$regex": name, "$options": "i"}
	}

	// Opções de paginação
	limit := 10
	page := 1
	opts := options.Find().SetLimit(int64(limit)).SetSkip(int64((page - 1) * limit))

	cursor, err := pc.DB.Products.Find(ctx, filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar produtos"})
		return
	}
	defer cursor.Close(ctx)

	var products []models.Product
	if err := cursor.All(ctx, &products); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao decodificar produtos"})
		return
	}

	c.JSON(http.StatusOK, products)
}