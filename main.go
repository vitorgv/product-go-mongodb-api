package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/product-go-mongodb-api/controllers"
	"github.com/product-go-mongodb-api/database"
	"github.com/gin-gonic/gin"
)

func main() {
	// MongoDB Configuration
	db, err := database.NewMongoDB("mongodb://localhost:27017", "product_api")
	if err != nil {
		log.Fatalf("Error connecting to MongoDB: %v", err)
	}
	defer db.Close()

	// Inicializar controladores
	productController := controllers.NewProductController(db)
	categoryController := controllers.NewCategoryController(db)
	postController := controllers.NewPostController(db)
	uploadController := controllers.NewUploadController("./uploads")

	// Router Configuration
	router := gin.Default()

	// Middleware para CORS
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// Servir arquivos estáticos
	router.Static("/uploads", "./uploads")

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

	// Iniciar servidor
	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Iniciar servidor em uma goroutine
	go func() {
		log.Println("Servidor iniciado na porta 8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro ao iniciar servidor: %v", err)
		}
	}()

	// Configurar graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Desligando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Erro ao desligar servidor: %v", err)
	}
	log.Println("Servidor encerrado com sucesso")
}