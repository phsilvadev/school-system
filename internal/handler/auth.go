package handler

import (
	"fmt"
	"net/http"
	"school/system/internal/service"
	"school/system/pkg"
	"school/system/pkg/binder"

	"github.com/gin-gonic/gin"
)

type AuthHandle struct {
	authService *service.AuthService
}

func NewAuthHandle(authService *service.AuthService) *AuthHandle{
	return &AuthHandle{authService: authService}
}


func(h *AuthHandle) Login(c *gin.Context){
	type Credentials struct {
		Email string `json:"email"`
		Password string `json:"password"`
	} 

	data, ok := binder.BindJSON[Credentials](c)
	if !ok {
		return
	}

	user, err := h.authService.Autentication(data.Email, data.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciais inválidas"})
		return
	}

	// idStr := strconv.FormatUint(uint64(user.ID), 10)

	// Gera JWT
	accessToken, refreshToken, err := pkg.GenerateTokens(user.ID, user.Role.Name, user.Role.Permissions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao gerar token"})
		return
	}

	// Retorna token pro frontend
	c.JSON(http.StatusOK, gin.H{"accessToken": accessToken, "refreshToken": refreshToken})

}

func (h *AuthHandle) Register(c *gin.Context){

	type Credentials struct{
		Email string `json:"email"`
		Name string `json:"name"`
		Role int `json:"role"`
	}

	data, ok := binder.BindJSON[Credentials](c)
	if !ok {
		return
	}

	fmt.Println(data)


}