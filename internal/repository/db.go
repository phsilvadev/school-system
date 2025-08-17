package repository

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB


func ConnectDB(){

	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: não foi possível carregar o arquivo .env")
	}

	// Busca as variáveis
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	timezone := os.Getenv("DB_TIMEZONE")


	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s",
		host, user, password, dbname, port, timezone,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil{
		log.Fatalf("Erro ao conectar com banco: %v", err)
	}

	log.Println("✅ Banco de dados conectado com sucesso!")

	sqlDB, err := db.DB()
	if err != nil{
		log.Fatalf("Erro ao configurar conexão: %v", err)
	}

	log.Println("✅ configuração da conexão feita com sucesso!")

	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db

}