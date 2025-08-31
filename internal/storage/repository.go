package storage

import (
	"context"
	"database/sql"
	"fmt"

	"mock/internal/storage/model"
	"mock/pkg/logger"
)

type Repository interface {
	Close() error
	CreateUser(ctx context.Context, user *model.User) (*model.User, error)
	DeleteUser(ctx context.Context, id int64) error
	GetAllUser(ctx context.Context) ([]*model.User, error)
}

type repository struct {
	db     *sql.DB
	logger logger.Logger
}

func NewRepository(db *sql.DB) Repository {
	return &repository{
		db:     db,
		logger: logger.NewLogger("repository"),
	}
}

func (p *repository) Close() error {
	return p.db.Close()
}

func (p *repository) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	query := `
		INSERT INTO users(
			name, sex, city, country
		) VALUES($1,$2,$3,$4)
	`

	resp, err := p.db.ExecContext(ctx, query, user.Name, user.Sex, user.City, user.Country)
	if err != nil {
		p.logger.Error(err)
		return nil, err
	}

	user.ID, _ = resp.LastInsertId()

	p.logger.Info("Successful insertion!")
	return user, nil
}

func (p *repository) DeleteUser(ctx context.Context, id int64) error {
	query := `
		DELETE FROM users
		WHERE id = $1;
	`

	_, err := p.db.Exec(query, id)
	if err != nil {
		p.logger.Error(err)
		return err
	}

	p.logger.Info(fmt.Sprintf("Successfully deleted user with id: %d", id))
	return nil
}

func (p *repository) GetAllUser(ctx context.Context) ([]*model.User, error) {
	query := `
		SELECT * FROM users
	`

	rows, err := p.db.QueryContext(ctx, query)
	if err != nil {
		p.logger.Error(err)
		return nil, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		user := &model.User{}
		if err := rows.Scan(&user.ID, &user.Name, &user.Sex, &user.City, &user.Country); err != nil {
			p.logger.Error(err)
			return nil, err
		}

		users = append(users, user)
	}

	p.logger.Info("Retrieve successful!")
	return users, nil
}
