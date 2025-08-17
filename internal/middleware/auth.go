package middleware

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

var JwtSecret []byte

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar o arquivo .env")
	}

	JwtSecret = []byte(os.Getenv("JWT_KEY"))
}


func AuthRequest(allowedRoles []string, requiredPermissions ...string) gin.HandlerFunc{
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")

		if authHeader == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token ausente"})
			return
		}

		parts := strings.Split(authHeader, "")
		if len(parts) != 2 || parts[0] != "Bearer"{
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "formato inválido do token"})
			return
		}

		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return JwtSecret, nil
		})

		if err != nil || !token.Valid {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		// Extrai os claims do token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		role := claims["role"].(string)
		perms := toStringSlice(claims["permissions"])

		// Salva no contexto
		ctx.Set("userID", claims["user_id"])
		ctx.Set("userRole", role)
		ctx.Set("userPermissions", perms)

		// Verifica role
		if !isRoleAllowed(role, allowedRoles) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "role sem permissão"})
			return
		}

		// Verifica permissões
		for _, p := range requiredPermissions {
			if !hasPermission(perms, p) {
				ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permissão negada"})
				return
			}
		}

		ctx.Next()
	}
}

// helper para roles
func isRoleAllowed(role string, allowed []string) bool {
	for _, r := range allowed {
		if r == role {
			return true
		}
	}
	return false
}

// helper para permissões
func hasPermission(perms []string, required string) bool {
	for _, p := range perms {
		if p == required {
			return true
		}
	}
	return false
}

// converte qualquer []interface{} para []string
func toStringSlice(raw interface{}) []string {
	var result []string
	if raw == nil {
		return result
	}
	if arr, ok := raw.([]interface{}); ok {
		for _, item := range arr {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
	}
	return result
}