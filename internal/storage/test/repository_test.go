package storage

import (
	"context"
	"regexp"
	"testing"

	"mock/internal/storage"
	"mock/internal/storage/model"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestRepository(t *testing.T) {
	mockDb, mock, err := sqlmock.New()
	assert.NoError(t, err)

	repository := storage.NewRepository(mockDb)
	defer repository.Close()
	user := &model.User{
		Name:    "user1",
		Sex:     "M",
		City:    "NY",
		Country: "USA",
	}

	// Insert in database
	query := `
		INSERT INTO users(
			name, sex, city, country
		) VALUES($1,$2,$3,$4)
	`
	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs(user.Name, user.Sex, user.City, user.Country).
		WillReturnResult(sqlmock.NewResult(1, 1))
	resp, err := repository.CreateUser(context.Background(), user)
	assert.NoError(t, err)
	assert.Equal(t, resp.ID, int64(1))
	assert.NoError(t, mock.ExpectationsWereMet())

	// Delete data
	query = `
		DELETE FROM users
		WHERE id = $1;
	`
	mock.ExpectExec(regexp.QuoteMeta(query)).WithArgs(1).WillReturnResult(sqlmock.NewResult(0, 1))
	err = repository.DeleteUser(context.Background(), int64(1))
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())

	// Get all data
	user.ID = 1
	query = `SELECT * FROM users`
	mockRows := sqlmock.NewRows([]string{"id", "name", "sex", "city", "country"}).
		AddRow(1, "user1", "M", "NY", "USA").
		AddRow(2, "Jane Smith", "Female", "Los Angeles", "USA")

	mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(mockRows)
	users, err := repository.GetAllUser(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, users[0], user)
	assert.NoError(t, mock.ExpectationsWereMet())
}
