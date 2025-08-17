package pkg

import (
	"log"
	"os"
	"school/system/internal/domain"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

var JwtKey []byte // com J maiúsculo para ser acessível de fora


type Claims struct {
	UserID string `json:"userId"`
	Permissions []domain.Permission
	Role string
	jwt.RegisteredClaims
}

// init é executado automaticamente ao importar o pacote
func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar o arquivo .env")
	}

	JwtKey = []byte(os.Getenv("JWT_KEY"))
}


func GenerateTokens(userID uint, role string, permissions []domain.Permission) (string, string, error) {
	accessExpiration := time.Now().Add(15 * time.Minute)
	refreshExpiration := time.Now().Add(7 * 24 * time.Hour)


	
	idStr := strconv.FormatUint(uint64(userID), 10)

	accessClaims := &Claims{
		UserID: idStr,
		Permissions: permissions,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExpiration),
		},
	}

	refreshClaims := &Claims{
		UserID: idStr ,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExpiration),
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(JwtKey)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(JwtKey)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}