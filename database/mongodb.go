package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB representa a conexão com o banco de dados MongoDB
type MongoDB struct {
	Client     *mongo.Client
	Database   *mongo.Database
	Products   *mongo.Collection
	Categories *mongo.Collection
	Posts      *mongo.Collection
}

// NewMongoDB cria uma nova conexão com o MongoDB
func NewMongoDB(uri string, dbName string) (*MongoDB, error) {
	// Configuração do MongoDB
	clientOptions := options.Client().ApplyURI(uri)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping para verificar a conexão
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	log.Println("Conectado ao MongoDB com sucesso!")

	// Configuração das coleções
	database := client.Database(dbName)
	products := database.Collection("products")
	categories := database.Collection("categories")
	posts := database.Collection("posts")

	return &MongoDB{
		Client:     client,
		Database:   database,
		Products:   products,
		Categories: categories,
		Posts:      posts,
	}, nil
}

// Close fecha a conexão com o MongoDB
func (m *MongoDB) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	m.Client.Disconnect(ctx)
	log.Println("Conexão com MongoDB fechada")
}