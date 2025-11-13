package usecases

import (
	"context"
	"status-service/internal/domain/entities"
)

type GetRequest struct {
	EntryNumbers []int
}

type GetResponse struct {
	LinkList []entities.Link
}

type GetRepository interface {
	Get(ctx context.Context, entryNumber int) ([]entities.Link, error)
}

type GetService struct {
	repo GetRepository
}

func NewGetService(repo GetRepository) *GetService {
	return &GetService{
		repo: repo,
	}
}

func (s *GetService) Get(ctx context.Context, req GetRequest) (GetResponse, error) {
	generalList := []entities.Link{}
	seenMap := make(map[entities.Link]struct{})
	for i := len(req.EntryNumbers) - 1; i >= 0; i-- {
		entryNumber := req.EntryNumbers[i]
		if err := ctx.Err(); err != nil {
			return GetResponse{}, err
		}

		list, err := s.repo.Get(ctx, entryNumber)
		if err != nil {
			return GetResponse{}, err
		}
		for _, link := range list {
			if _, ok := seenMap[link]; !ok {
				generalList = append(generalList, link)
				seenMap[link] = struct{}{}
			}
		}
	}
	return GetResponse{LinkList: generalList}, nil
}
