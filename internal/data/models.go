package data

import (
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRecordNotFound = errors.New("record not found")
	ErrEditConflict   = errors.New("edit conflict")
)

type Models struct {
	DB *pgxpool.Pool
}

func NewModels(db *pgxpool.Pool) Models {
	return Models{DB: db}
}
