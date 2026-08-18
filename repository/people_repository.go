// Your repository code is the database communication layer.
package repository

import (
	"context"

	db "people-api/db/generated"
)

// "Create a box called PeopleRepository and put the database queries inside that box."
type PeopleRepository struct {
	Queries *db.Queries
}

// Create a new PeopleRepository and put the SQLC queries inside it.
func NewPeopleRepository(queries *db.Queries) *PeopleRepository {
	return &PeopleRepository{
		Queries: queries,
	}
}

// "Give me people from the database, and I will tell you how many people I want and where to start."  ctx     → request information
// ctx can tell the database operation things like:

// ⏹️ Cancel — user/request was cancelled
// ⏰ Timeout — don't let the query run too long
// 🔗 Request context — this database operation belongs to this request
// So in your code:

func (r *PeopleRepository) GetAllPeople(
	ctx context.Context,
	limit int32,
	offset int32,
) ([]db.Person, error) {

	params := db.GetAllPeopleParams{
		Limit:  limit,
		Offset: offset,
	}

	return r.Queries.GetAllPeople(ctx, params)
}

//this is getbypersonbyid function which will get the person by id from the database and return the person object and error if any
//and aslo countpeople function which will count the number of people in the database and return the count and error if any
func (r *PeopleRepository) GetPersonByID(
	ctx context.Context,
	playerID string,
) (db.Person, error) {

	return r.Queries.GetPersonByID(ctx, playerID)
}

func (r *PeopleRepository) CountPeople(
	ctx context.Context,
) (int64, error) {

	return r.Queries.CountPeople(ctx)
}