package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// UploadController gerencia o upload de imagens
type UploadController struct {
	UploadDir string
}

// NewUploadController cria um novo controlador de upload
func NewUploadController(uploadDir string) *UploadController {
	// Criar diretório de upload se não existir
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, 0755)
	}
	return &UploadController{UploadDir: uploadDir}
}

// UploadImage faz o upload de uma imagem
func (uc *UploadController) UploadImage(c *gin.Context) {
	// Obter o arquivo do formulário
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Arquivo de imagem não fornecido"})
		return
	}

	// Verificar extensão do arquivo
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
	}

	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de arquivo não suportado. Use jpg, jpeg, png ou gif"})
		return
	}

	// Gerar nome único para o arquivo
	filename := uuid.New().String() + ext
	filePath := filepath.Join(uc.UploadDir, filename)

	// Salvar o arquivo
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao salvar arquivo"})
		return
	}

	// Construir URL da imagem
	imageURL := fmt.Sprintf("/uploads/%s", filename)

	c.JSON(http.StatusOK, gin.H{
		"filename": filename,
		"url":      imageURL,
		"size":     file.Size,
	})
}