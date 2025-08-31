package db

import (
	"context"
	"database/sql"
	"time"

	"mock/pkg/logger"
)

func NewPostgreDB(url string) (*sql.DB, error) {
	logger := logger.NewLogger("postgres")

	db, err := sql.Open("postgres", url)
	if err != nil {
		logger.Error(err)
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		logger.Error(err)
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	logger.Info("Connected to database!!")
	return db, nil
}
