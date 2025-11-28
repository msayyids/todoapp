package config

import (
	"fmt"
	"os"
	"todoapp/entity"

	_ "github.com/joho/godotenv/autoload"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func DbConnection() *gorm.DB {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")

	dsn := fmt.Sprintf(
		"host=%v user=%v password=%v dbname=%v port=%v sslmode=%v",
		dbHost, dbUser, dbPassword, dbName, dbPort, dbSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		// Panic saat error GORM
		panic(fmt.Errorf("failed to connect to database: %w", err))
	}
	if err := db.Exec(
		`
        DO $$ BEGIN
            IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'priority_status') THEN
                CREATE TYPE priority_status AS ENUM ('low', 'medium', 'high');
            END IF;
        END $$;
    `,
	).Error; err != nil {
		panic(fmt.Errorf("failed to create ENUM type: %w", err))
	}

	err = db.AutoMigrate(&entity.Todo{}, &entity.Category{})
	if err != nil {
		panic(fmt.Errorf("failed to auto migrate database schema: %w", err))
	}
	return db
}
