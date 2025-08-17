package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type StudentHandler struct{}

func NewStudentHandler() *StudentHandler {
	return &StudentHandler{}
}

func (h *StudentHandler) GetAll(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Listar todos os alunos"})
}

func (h *StudentHandler) Create(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "Aluno criado"})
}

func (h *StudentHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"message": "Buscar aluno por ID", "id": id})
}

func (h *StudentHandler) Update(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"message": "Atualizar aluno", "id": id})
}

func (h *StudentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"message": "Excluir aluno", "id": id})
}
