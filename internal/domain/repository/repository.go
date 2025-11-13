package repository

import (
	"context"
	"status-service/internal/domain/entities"
)

type Repository interface {
	Create(ctx context.Context, attrs []entities.LinkAttrs, ents *[]entities.Link) (int, error)
	Get(ctx context.Context, entryNumber int) ([]entities.Link, error)
}
