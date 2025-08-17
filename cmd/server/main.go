package main

import (
	"log"
	"school/system/internal/domain"
	"school/system/internal/repository"
	"school/system/internal/router"
	"school/system/internal/seed"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func runSeed(db *gorm.DB) error {
	if err := seed.SeedPermission(db); err != nil{
		return err
	}

	return nil
}


func main(){

	repository.ConnectDB()

	repository.DB.AutoMigrate(&domain.Permission{} ,&domain.Role{}, &domain.User{})
	
	if err := runSeed(repository.DB); err != nil{
		log.Fatal(err)
	}

	r := gin.Default()
	router.SetupRoutes(r)
	r.Run(":8080")
}