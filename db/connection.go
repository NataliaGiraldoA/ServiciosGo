package db

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect() {
	// Configura tu conexión a PostgreSQL
	dsn := "host=localhost user=vinilosuser password=1234 dbname=vinilosbd port=5432 sslmode=disable TimeZone=America/Bogota"

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Para ver las queries SQL
	})

	if err != nil {
		log.Fatal("Error al conectar a la base de datos:", err)
	}

	fmt.Println("Conexión exitosa a PostgreSQL")
}

// GetDB retorna la instancia de la base de datos
func GetDB() *gorm.DB {
	return DB
}
