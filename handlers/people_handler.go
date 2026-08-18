// Handler = HTTP work

package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"people-api/repository"
)

// The Handler has a Repository inside it.  Handler asks Repository to get a person from the database.
type PeopleHandler struct {
	Repo *repository.PeopleRepository
}

// It creates a new Handler and puts the already-existing Repository inside it.
func NewPeopleHandler(repo *repository.PeopleRepository) *PeopleHandler {
	return &PeopleHandler{
		Repo: repo,
	}
}

// // Reject invalid page values such as 0, -1, or non-numeric values like "abc".
// strconv.Atoi() is used to convert the page value from a string into an integer.
func (h *PeopleHandler) GetPeople(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "page must be a positive number",
		})
		return
	}

	// If the user doesn't provide a limit → default is 10. If the user provides 0, negative, or non-number → return an error. 👍
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "limit must be a positive number",
		})
		return
	}
// page = 2
// limit = 10
// Skip the first 10 people.
	offset := (page - 1) * limit

	// This code is used to ask the Repository to get people from the database and handle any database errors
	people, err := h.Repo.GetAllPeople(
		c.Request.Context(),
		int32(limit),
		int32(offset),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
// How many people are there in the database in total? and error handling if the database query fails. This is used for pagination.
	total, err := h.Repo.CountPeople(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": people,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}
// 1. Get the ID from the URL
// 2."Repository, please find person with ID 1 in the database."
//3. Check if there was an error
// 4. If person exists
func (h *PeopleHandler) GetPersonByID(c *gin.Context) {
	playerID := c.Param("id")

	person, err := h.Repo.GetPersonByID(
		c.Request.Context(),
		playerID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "person not found",
		})
		return
	}

	c.JSON(http.StatusOK, person)
}