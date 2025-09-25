# Product and Post Management System

Basic product management system with RESTful API, support for Markdown posts and image uploads.

## Features

- Product management (name, description, price, quantity, category)
- Category management
- Listing with category filter and name search
- CRUD for posts with Markdown editing
- Image upload
- RESTful API for external access
- Search by tags and title

## Requirements

- Go 1.16+
- MongoDB
- Gin Web Framework

## Project Structure

```
product-go-mongodb-api/
├── controllers/         # API Controllers
├── database/            # MongoDB Connection
├── models/              # Data Models
├── uploads/             # Directory for image uploads
├── test/                # API Tests
├── go.mod               # Go Dependencies
├── main.go              # Application entry point
└── README.md            # Documentation
```

## Installation and Execution

1. Make sure MongoDB is running on the default port (27017)
2. Run the application:
   ```
   go run main.go
   ```
3. The API will be available at `http://localhost:8080`

## API Endpoints

### Products

- `GET /api/products` - List products (with optional filters: category_id, name)
- `GET /api/products/:id` - Get product by ID
- `POST /api/products` - Create product
- `PUT /api/products/:id` - Update product
- `DELETE /api/products/:id` - Delete product

### Categories

- `GET /api/categories` - List categories
- `GET /api/categories/:id` - Get category by ID
- `POST /api/categories` - Create category
- `PUT /api/categories/:id` - Update category
- `DELETE /api/categories/:id` - Delete category

### Posts

- `GET /api/posts` - List posts (with optional filters: tag, title)
- `GET /api/posts/search` - Search posts by query (q)
- `GET /api/posts/:id` - Get post by ID
- `POST /api/posts` - Create post
- `PUT /api/posts/:id` - Update post
- `DELETE /api/posts/:id` - Delete post

### Image Upload

- `POST /api/upload` - Image upload (returns URL)

## Tests

To run the tests:

```
go test ./test -v
```