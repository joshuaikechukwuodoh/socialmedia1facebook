package db

import (
	"log"
	"os"

	"github.com/joshuaikechukwuodoh/fiber-social-api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var Database *DbInstance

type DbInstance struct {
	Db *gorm.DB
}

func ConnectDb() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("Failed to connect to the database!", err)
	}
	db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}, &models.Like{}, &models.Follow{})
	Database = &DbInstance{
		Db: db,
	}
}
