package routes

import (
	"github.com/gin-gonic/gin"

	"people-api/handlers"
)

func RegisterPeopleRoutes(
	router *gin.Engine,
	handler *handlers.PeopleHandler,
) {
	router.GET("/people", handler.GetPeople)
	router.GET("/people/:id", handler.GetPersonByID)
}