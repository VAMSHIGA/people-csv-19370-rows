package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"people-api/database"
	db "people-api/db/generated"
	"people-api/handlers"
	"people-api/repository"
	"people-api/routes"
)

func main() {

	// Connect to MySQL
	sqlDB, err := database.ConnectDB()
	if err != nil {
		log.Fatal("database connection failed:", err)
	}
	defer sqlDB.Close()

	// Create SQLC Queries
	queries := db.New(sqlDB)

	// Create repository
	peopleRepository := repository.NewPeopleRepository(queries)

	// Create handler
	peopleHandler := handlers.NewPeopleHandler(peopleRepository)

	// Create Gin router
	router := gin.Default()

	// Register routes
	routes.RegisterPeopleRoutes(router, peopleHandler)

	// Start server
	log.Println("Server running on http://localhost:8087")

	if err := router.Run(":8087"); err != nil {
		log.Fatal(err)
	}
}